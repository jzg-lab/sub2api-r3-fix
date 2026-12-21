<script setup lang="ts">
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import { useRouter } from "vue-router";
import { useAppStore } from "@/stores/app";
import { useAuthStore } from "@/stores/auth";
import { useStepUp, isStepUpCancelled } from "@/composables/useStepUp";
import { useClipboard } from "@/composables/useClipboard";
import {
  teamsAPI,
  type Workspace,
  type TeamMember,
  type TeamKey,
} from "@/api/teams";
import Icon from "@/components/icons/Icon.vue";
import BaseDialog from "@/components/common/BaseDialog.vue";
import TotpStepUpDialog from "@/components/auth/TotpStepUpDialog.vue";
import TeamKeyFields from "./TeamKeyFields.vue";
import { money, errorText } from "./common";

const props = defineProps<{ team: Workspace }>();
const emit = defineEmits<{ refresh: [] }>();
const { t } = useI18n();
const auth = useAuthStore();
const app = useAppStore();
const router = useRouter();
const step = useStepUp();
const { copyToClipboard } = useClipboard();
type Action =
  | "invite"
  | "edit"
  | "remove"
  | "reset"
  | "leave"
  | "newKey"
  | "editKey"
  | "rotate"
  | "delete"
  | "deposit"
  | "withdraw"
  | "admin_adjust"
  | "transfer"
  | "dissolve"
  | "disable"
  | "enable"
  | "revoke";
const action = ref<Action>();
const target = ref<TeamMember>();
const key = ref<Partial<TeamKey>>({});
const selected = ref(0);
const password = ref("");
const amount = ref<number>();
const note = ref("");
const invite = ref({
  invite_type: "direct",
  role: "member",
  email: "",
  max_uses: 1,
  expires_in_hours: 168,
});
const receipt = ref("");
const busy = ref(false);
const error = ref("");
const wallet = computed(() =>
  ["deposit", "withdraw", "admin_adjust"].includes(action.value || ""),
);
const editingKey = computed(
  () => action.value === "newKey" || action.value === "editKey",
);
const verify = computed(
  () =>
    wallet.value ||
    ["transfer", "dissolve", "newKey", "rotate"].includes(action.value || ""),
);
const active = computed(() =>
  props.team.members.filter((m) => m.role !== "owner" && m.status === "active"),
);
let reference = "";
function open(next: Action, member?: TeamMember, k?: TeamKey, id = 0) {
  if (busy.value) return;
  error.value = password.value = note.value = receipt.value = "";
  target.value = member ? { ...member } : undefined;
  key.value = k
    ? { ...k, status: k.status === "disabled" ? "disabled" : "active" }
    : { group_ids: [] };
  invite.value = {
    invite_type: "direct",
    role: "member",
    email: "",
    max_uses: 1,
    expires_in_hours: 168,
  };
  selected.value = id;
  amount.value = undefined;
  action.value = next;
  if (wallet.value) reference = crypto.randomUUID();
}
defineExpose({ open });
function close() {
  if (busy.value) return;
  password.value = receipt.value = "";
  action.value = undefined;
}
async function submit() {
  if (busy.value || !action.value) return;
  const op = action.value;
  const { id, my_role } = props.team;
  const api = teamsAPI(my_role === "platform");
  const secret = { password: password.value };
  busy.value = true;
  error.value = "";
  try {
    await step.run(async () => {
      switch (op) {
        case "invite": {
          const { invite_type, role, expires_in_hours, email, max_uses } =
            invite.value;
          const data = await api.invite(id, {
            invite_type,
            role,
            expires_in_hours,
            ...(invite_type === "direct"
              ? { email, max_uses: 1 }
              : { max_uses }),
          });
          if (data.token)
            receipt.value =
              window.location.origin + "/teams/invite/" + data.token;
          break;
        }
        case "revoke":
          await api.revoke(id, selected.value);
          break;
        case "edit":
        case "reset":
        case "remove": {
          const m = target.value!;
          const body =
            op === "reset"
              ? { reset_quota: true }
              : op === "remove"
                ? { status: "removed" }
                : {
                    role: m.role,
                    status: m.status,
                    quota_limit: Number(m.quota_limit || 0),
                  };
          await api.member(id, m.user_id, body);
          break;
        }
        case "newKey":
        case "editKey":
        case "delete":
        case "rotate": {
          const data = await api.keys(id, {
            ...Object.fromEntries(
              Object.entries(key.value).filter(([, v]) => v !== ""),
            ),
            ...secret,
            action:
              op === "newKey" ? "create" : op === "editKey" ? "update" : op,
          });
          receipt.value = data.key;
          break;
        }
        case "disable":
        case "enable":
          await api.status(id, op === "disable" ? "disabled" : "active");
          break;
        case "deposit":
        case "withdraw":
        case "admin_adjust":
          await api.wallet(id, {
            ...secret,
            amount: amount.value,
            ref_id: reference,
            note: note.value,
            action: op,
          });
          break;
        case "leave":
          await api.member(id, auth.user!.id, { status: "removed" });
          break;
        case "transfer":
        case "dissolve":
          await api.lifecycle(id, {
            ...secret,
            action: op,
            target_user_id: selected.value,
          });
          break;
      }
    });
    if (wallet.value || op === "dissolve")
      void auth.refreshUser().catch(() => {});
    if (!receipt.value) {
      action.value = undefined;
      app.showSuccess(t("teams.done"));
    }
    if (op === "leave" || op === "dissolve") await router.replace(api.root);
    else emit("refresh");
  } catch (e) {
    if (!isStepUpCancelled(e)) error.value = errorText(e, t("teams.failed"));
  } finally {
    password.value = "";
    busy.value = false;
  }
}
</script>
<template>
  <BaseDialog
    :show="!!action"
    :width="editingKey && !receipt ? 'wide' : 'normal'"
    :title="action ? t('teams.' + action) : ''"
    :close-on-escape="!receipt"
    :show-close-button="!busy"
    @close="close"
  >
    <div v-if="receipt" class="space-y-4">
      <p>
        {{ team.name }} ·
        {{ t(action === "invite" ? "teams.linkHint" : "teams.keyHint") }}
      </p>
      <textarea
        readonly
        class="input w-full break-all font-mono"
        rows="3"
        :value="receipt"
      />
      <div class="team-bar justify-end">
        <button class="btn btn-secondary" @click="close">
          {{ t("teams.close") }}
        </button>
        <button class="btn btn-primary" @click="copyToClipboard(receipt)">
          {{ t("teams.copy") }}
        </button>
      </div>
    </div>
    <form v-else-if="action" class="space-y-4 text-sm" @submit.prevent="submit">
      <div class="team-bar">
        <strong>{{ team.name }}</strong><span v-if="target" class="team-pill">{{
          target.username
        }}</span
        ><span v-if="key.id" class="team-pill">{{ key.name }}</span>
      </div>
      <div v-if="action === 'invite'" class="team-fields">
        <div class="invite-options col-span-2">
          <label v-for="kind in ['direct', 'link']" :key="kind">
            <input
              v-model="invite.invite_type"
              type="radio"
              name="invite_type"
              :value="kind"
              class="sr-only"
            />
            <span
              ><Icon :name="kind === 'direct' ? 'mail' : 'link'" size="sm" />{{
                t("teams." + kind)
              }}</span
            >
          </label>
        </div>
        <template v-if="invite.invite_type === 'direct'">
          <label class="col-span-2"
            >{{ t("teams.email")
            }}<input
              v-model.trim="invite.email"
              class="input"
              type="email"
              required
          /></label>
          <p class="team-muted col-span-2">{{ t("teams.directHint") }}</p>
        </template>
        <label v-else
          >{{ t("teams.uses")
          }}<input
            v-model.number="invite.max_uses"
            type="number"
            min="1"
            max="10000"
            required
            class="input"
        /></label>
        <label
          >{{ t("teams.hours")
          }}<input
            v-model.number="invite.expires_in_hours"
            required
            type="number"
            min="1"
            max="2160"
            class="input"
        /></label>
        <label v-if="team.my_role === 'owner'"
          >{{ t("teams.role") }}
          <select v-model="invite.role" class="input">
            <option value="member">{{ t("teams.member") }}</option>
            <option value="admin">{{ t("teams.admin") }}</option>
          </select>
        </label>
      </div>
      <div v-else-if="action === 'edit' && target" class="team-fields">
        <label v-if="team.my_role !== 'admin'"
          >{{ t("teams.role")
          }}<select v-model="target.role" class="input">
            <option value="member">{{ t("teams.member") }}</option>
            <option value="admin">{{ t("teams.admin") }}</option>
          </select></label
        >
        <label
          >{{ t("teams.status")
          }}<select v-model="target.status" class="input">
            <option value="active">{{ t("teams.active") }}</option>
            <option value="suspended">{{ t("teams.suspended") }}</option>
          </select></label
        >
        <label class="col-span-2"
          >{{ t("teams.quota")
          }}<input
            v-model.number="target.quota_limit"
            class="input"
            type="number"
            min="0"
            step="0.00000001"
            :placeholder="t('teams.quotaHint')"
        /></label>
      </div>
      <TeamKeyFields v-else-if="editingKey" v-model="key" />
      <div v-else-if="wallet" class="team-fields">
        <div class="wallet-preview col-span-2">
          <div>
            {{ t("teams.available") }}<strong>{{ money(team.balance) }}</strong>
          </div>
          <div v-if="action !== 'admin_adjust'">
            {{ t("teams.personal")
            }}<strong>{{ money(auth.user?.balance) }}</strong>
          </div>
        </div>
        <label class="col-span-2"
          >{{ t("teams.amount")
          }}<input
            v-model.number="amount"
            class="input"
            type="number"
            :min="action === 'admin_adjust' ? undefined : 0.00000001"
            step="0.00000001"
            required
        /></label>
        <p v-if="action === 'admin_adjust'" class="team-muted col-span-2">
          {{ t("teams.amountHint") }}
        </p>
        <label class="col-span-2"
          >{{ t("teams.note")
          }}<input
            v-model.trim="note"
            maxlength="500"
            class="input"
            :required="action === 'admin_adjust'"
        /></label>
      </div>
      <p
        v-else-if="
          [
            'leave',
            'transfer',
            'dissolve',
            'remove',
            'disable',
            'rotate',
            'delete',
          ].includes(action)
        "
        class="team-caution"
      >
        {{ t("teams." + action + "Hint") }}
      </p>
      <label v-if="action === 'transfer'" class="block"
        >{{ t("teams.target")
        }}<select v-model="selected" class="input mt-2 w-full">
          <option v-for="m in active" :key="m.user_id" :value="m.user_id">
            {{ m.username }} · #{{ m.user_id }}
          </option>
        </select></label
      >
      <label v-if="verify" class="block"
        >{{ t("teams.password")
        }}<input
          v-model="password"
          type="password"
          autocomplete="current-password"
          class="input mt-2 w-full"
      /></label>
      <p v-if="error" class="team-caution" role="alert">{{ error }}</p>
      <div class="team-bar justify-end">
        <button
          type="button"
          class="btn btn-secondary"
          :disabled="busy"
          @click="close"
        >
          {{ t("teams.cancel") }}
        </button>
        <button
          class="btn"
          :class="
            ['delete', 'dissolve', 'remove', 'leave', 'disable'].includes(
              action,
            )
              ? 'btn-danger'
              : 'btn-primary'
          "
          :disabled="
            busy ||
            (editingKey && !key.group_ids?.length) ||
            (action === 'transfer' && !selected) ||
            (wallet && !amount)
          "
        >
          {{ t("teams.confirm") }}
        </button>
      </div>
    </form>
  </BaseDialog>
  <TotpStepUpDialog :controller="step" />
</template>
