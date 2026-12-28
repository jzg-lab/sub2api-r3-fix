package repository

import (
	"strconv"

	"github.com/redis/go-redis/v9"
)

func trialStatsKey(id int64) string { return "account:trial:v1:" + strconv.FormatInt(id, 10) }

// One bounded hash per upstream. Minutes hold counts only. The last 50 valid
// follow-ups carry token counts and an opaque tag for the outlier snapshot.
const trialStatsLua = `
-- Keep one prefix sum per occupied minute. After a long idle period find
-- the first live minute in at most nine reads, without walking empty minutes.
local function advance(k, minute)
  local last, first = unpack(redis.call('HMGET', k, 'minute', 'first'))
  if not last then return nil end
  if minute - last >= 360 then
    redis.call('DEL', k)
    return nil
  end
  if minute - first < 360 then return tonumber(last) end
  local index, seq = unpack(redis.call('HMGET', k, 'base', 'seq'))
  local lo, hi = tonumber(index)+1, tonumber(seq)
  while lo < hi do
    local mid = math.floor((lo+hi)/2)
    local stamp = redis.call('HGET', k, 'm'..(mid%360))
    if minute - string.match(stamp, '^%d+') >= 360 then lo = mid+1 else hi = mid end
  end
  local row = redis.call('HGET', k, 'm'..(lo%360))
  local at, attempts, visits = string.match(row, '^(%d+):(%d+):(%d+)$')
  redis.call('HSET', k, 'first', at, 'base', lo, 'a0', attempts, 'v0', visits)
  return tonumber(last)
end
`

// Run in the existing observation script, never for a rejected queue slot.
const recordTrialLua = `
local k = KEYS[2]
if k then
  local last = advance(k, bucket)
  if not last or bucket > last then
    local seq = redis.call('HINCRBY', k, 'seq', 1)
    if not last then redis.call('HSET', k, 'first', bucket, 'base', seq, 'epoch', bucket) end
    local a, v = unpack(redis.call('HMGET', k, 'attempts', 'visits'))
    local stamp = bucket..':'..(a or 0)..':'..(v or 0)
    redis.call('HSET', k, 'm'..(seq%360), stamp, 'minute', bucket)
  end
  redis.call('HINCRBY', k, 'attempts', 1)
  if success == 1 and ARGV[7] == '1' and tonumber(ARGV[4]) > 0 then
    -- The difference between two prefix sums gives the token totals for any suffix.
    local visits, read, input, at = unpack(redis.call('HMGET', k, 'visits', 'r', 'i', 'last_visit'))
    local sample = (read or 0)..':'..(input or 0)..':'..ARGV[8]
    redis.call('HSET', k, 's'..((visits or 0)%50), sample, 'last_visit', math.max(now, at or 0))
    redis.call('HINCRBY', k, 'visits', 1)
    redis.call('HINCRBY', k, 'r', ARGV[3])
    redis.call('HINCRBY', k, 'i', ARGV[4])
  end
  redis.call('EXPIRE', k, 21600)
end
`

var readTrialStats = redis.NewScript(trialStatsLua + `
local minute = tonumber(ARGV[1])
local filter = ARGV[2] ~= '0' and redis.call('HGET', KEYS[1], '__window_minutes') == ARGV[3]
local result = {}
for j = 2, #KEYS do
  local k = KEYS[j]
  local attempts, visits, n, read, input, excluded, last = 0, 0, 0, 0, 0, 0, 0
  if advance(k, minute) then
    local row = redis.call('HMGET', k, 'attempts', 'visits', 'a0', 'v0', 'r', 'i', 'epoch', 'last_visit')
    attempts, visits = row[1]-(row[3] or 0), (row[2] or 0)-(row[4] or 0)
    n = math.min(50, visits)
    if n > 0 then
      last = tonumber(row[8] or 0)
      local start = row[2]-n
      local sample = redis.call('HGET', k, 's'..(start%50))
      local r, i = string.match(sample, '^(%d+):(%d+):')
      read, input = row[5]-r, row[6]-i
      if filter then
        local x = redis.call('HGET', KEYS[1], ARGV[j+2]..':'..row[7]..':'..start)
        if x then
          local count, xr, xi = string.match(x, '^(%d+):(%d+):(%d+)$')
          excluded, n, read, input = tonumber(count), n-count, read-xr, input-xi
        end
      end
    end
  end
  local offset = #result
  result[offset+1], result[offset+2] = attempts, visits-excluded
  result[offset+3], result[offset+4], result[offset+5] = n, read, input
  result[offset+6], result[offset+7] = excluded, last
end
return result
`)

// Snapshot the deduction for each remaining suffix in the group's expiring
// filter hash. New visits and age-based eviction both advance the start index.
var filterTrialStats = redis.NewScript(`
local k = KEYS[1]
local visits, read, input, epoch = unpack(redis.call('HMGET', k, 'visits', 'r', 'i', 'epoch'))
if not visits then return 0 end
local tags = {}
for i = 2, #ARGV do tags[ARGV[i]] = true end
local prefix = ARGV[1]..':'..epoch..':'
local n, xr, xi = 0, 0, 0
for j = visits-1, math.max(0,visits-50), -1 do
  local sample = redis.call('HGET', k, 's'..(j%50))
  local r, i, tag = string.match(sample, '^(%d+):(%d+):(.*)$')
  if tags[tag] then
    n, xr, xi = n+1, xr+(read-r), xi+(input-i)
  end
  if n > 0 then redis.call('HSET', KEYS[2], prefix..j, n..':'..xr..':'..xi) end
  read, input = r, i
end
return n
`)
