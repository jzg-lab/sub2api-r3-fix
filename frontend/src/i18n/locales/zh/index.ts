import enterprise from './enterprise'
import teams from './teams'
import activities from './activities'
import callRisk from './callRisk'
import tools from './tools'
import membership from './membership'
import adminAccessKeys from './adminAccessKeys'
import mcp from './mcp'
import landing from './landing'
import common from './common'
import dashboard from './dashboard'
import channelMonitorV2 from './channelMonitorV2'
import batchImage from './batchImage'
import admin from './admin'
import misc from './misc'

export default {
  enterprise,
  activities,
  callRisk,
  teams,
  ...tools,
  membership,
  adminAccessKeys,
  mcp,
  ...landing,
  ...common,
  ...dashboard,
  ...channelMonitorV2,
  ...batchImage,
  admin,
  ...misc,
}
