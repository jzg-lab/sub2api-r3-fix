import { beforeEach, describe, expect, it, vi } from "vitest";
import { flushPromises, mount, type VueWrapper } from "@vue/test-utils";
import { createI18n } from "vue-i18n";
import TeamsView from "@/views/user/TeamsView.vue";
import WorkspaceView from "@/views/user/TeamWorkspaceView.vue";
import teams from "@/i18n/locales/zh/teams";
import TeamLinks from "../TeamLinks.vue";
import { profile } from "../common";

const mock = vi.hoisted(() => ({
  route: {
    path: "/teams/4",
    meta: { requiresAdmin: false },
    params: { id: "4", token: "" },
  },
  get: vi.fn(),
  getAvailable: vi.fn(),
  post: vi.fn(),
  put: vi.fn(),
  push: vi.fn(),
  refreshUser: vi.fn(),
  showSuccess: vi.fn(),
}));
vi.mock("vue-router", () => ({
  useRoute: () => mock.route,
  useRouter: () => ({ push: mock.push }),
}));
vi.mock("@/api/client", () => ({ apiClient: mock }));
vi.mock("@/api/groups", () => ({
  userGroupsAPI: { getAvailable: mock.getAvailable },
}));
vi.mock("@/stores/app", () => ({
  useAppStore: () => ({ showSuccess: mock.showSuccess, showError: vi.fn() }),
}));
vi.mock("@/stores/auth", () => ({
  useAuthStore: () => ({
    user: { id: 2, balance: 50 },
    refreshUser: mock.refreshUser,
  }),
}));
vi.mock("@/composables/useClipboard", () => ({
  useClipboard: () => ({ copyToClipboard: vi.fn() }),
}));
vi.mock("@/components/layout/AppLayout.vue", () => ({
  default: { template: "<main><slot/></main>" },
}));
vi.mock("@/components/common/BaseDialog.vue", () => ({
  default: {
    props: ["show"],
    template: '<section v-if="show" role="dialog"><slot/></section>',
  },
}));
vi.mock("@/components/auth/TotpStepUpDialog.vue", () => ({
  default: { template: "<div/>" },
}));
vi.mock("@/components/icons/Icon.vue", () => ({
  default: { template: "<i/>" },
}));

function render(view: typeof TeamsView | typeof WorkspaceView) {
  return mount(view, {
    global: {
      plugins: [
        createI18n({
          legacy: false,
          locale: "zh",
          messages: { zh: { teams } },
        }),
      ],
      stubs: { RouterLink: true },
    },
  });
}
const button = (wrapper: VueWrapper, text: string) =>
  wrapper
    .findAll("button")
    .find((b) => (b.attributes("aria-label") || b.text()) === text);
const team = (role: string, allow = true) => ({
  ...profile(),
  id: 4,
  name: "星河工作室",
  status: "active",
  my_role: role,
  allow_member_key_creation: allow,
  members: [
    { user_id: 1, username: "星河", role: "owner", status: "active" },
    { user_id: 2, username: "万里", role: "member", status: "active" },
  ],
  invitations: [],
  keys: [
    {
      id: 1,
      name: "测试",
      user_id: 2,
      status: "active",
      group_ids: [3],
      group_name: "开发组",
      suffix: "abcd",
    },
  ],
});
async function workspace(role: string, allow = true) {
  mock.route.meta.requiresAdmin = role === "platform";
  mock.get.mockImplementation(async (path: string) => ({
    data:
      path.endsWith("/usage") || path.endsWith("/ledger")
        ? { members: [], items: [], total: 0, tokens: 0 }
        : { ...team(role, allow), balance: role === "member" ? undefined : 25 },
  }));
  const wrapper = render(WorkspaceView);
  await flushPromises();
  return wrapper;
}
beforeEach(() => {
  vi.resetAllMocks();
  mock.route.params.token = "";
  mock.route.meta.requiresAdmin = false;
  mock.refreshUser.mockResolvedValue({});
  mock.getAvailable.mockResolvedValue([]);
});
describe("team collaboration", () => {
  it("starts with 20 seats, 50 keys and member key creation enabled", async () => {
    mock.get
      .mockResolvedValueOnce({ data: { items: [], total: 0 } })
      .mockResolvedValueOnce({ data: [] });
    mock.post.mockResolvedValue({ data: { id: 4 } });
    const w = render(TeamsView);
    await flushPromises();
    await button(w, teams.create)!.trigger("click");
    const dialog = w.get("[role=dialog]");
    await dialog.get("input").setValue("测试组");
    await dialog.get("form").trigger("submit");
    await flushPromises();
    expect(mock.post).toHaveBeenCalledWith(
      "/teams",
      expect.objectContaining({
        name: "测试组",
        max_members: 20,
        max_api_keys: 50,
        allow_member_key_creation: true,
      }),
    );
    expect(mock.push).toHaveBeenCalledWith("/teams/4");
  });
  it("keeps the first team creation prompt after cancelling a failed attempt", async () => {
    mock.get
      .mockResolvedValueOnce({ data: { items: [], total: 0 } })
      .mockResolvedValueOnce({ data: [] });
    mock.post.mockRejectedValueOnce(new Error("创建失败"));
    const w = render(TeamsView);
    await flushPromises();
    await button(w, teams.create)!.trigger("click");
    const dialog = w.get("[role=dialog]");
    expect(dialog.get("details").element.open).toBe(false);
    await dialog.get("input").setValue("测试组");
    await dialog.get("form").trigger("submit");
    await flushPromises();
    expect(dialog.get("[role=alert]").text()).toBe("创建失败");
    await button(w, teams.cancel)!.trigger("click");
    expect(w.find("[role=alert]").exists()).toBe(false);
    expect(button(w, teams.create)).toBeDefined();
  });
  it("previews links and waits for explicit acceptance", async () => {
    mock.route.params.token = "invite";
    mock.post
      .mockResolvedValueOnce({
        data: [{ id: 5, team_name: "星河", role: "member" }],
      })
      .mockResolvedValueOnce({ data: { id: 4 } });
    const w = render(TeamsView);
    await flushPromises();
    expect(mock.post).toHaveBeenCalledTimes(1);
    expect(mock.get).not.toHaveBeenCalled();
    await button(w, teams.accept)!.trigger("click");
    await flushPromises();
    expect(mock.post).toHaveBeenCalledWith("/teams/invitations/respond", {
      id: 5,
      token: "invite",
      accept: true,
    });
    expect(mock.push).toHaveBeenCalledWith("/teams/4");
  });
  it("summarizes the top five spenders and combines the remaining members", async () => {
    mock.get
      .mockResolvedValueOnce({ data: team("owner") })
      .mockResolvedValueOnce({
        data: {
          members: [4, 2, 1, 1, 1, 0.75, 0.25].map((actual_cost, i) => ({
            user_id: i + 1,
            actual_cost,
          })),
          actual_cost: 10,
          total: 7,
          tokens: 1250,
          items: [],
        },
      });
    const w = render(WorkspaceView);
    await flushPromises();
    const rows = w.findAll(".distribution li");
    expect(rows).toHaveLength(6);
    expect(rows[0].text()).toContain("星河");
    expect(rows[0].text()).toContain("40.0%");
    expect(rows[5].text()).toContain(teams.others);
    expect(rows[5].text()).toContain("$1.00");
    expect(w.get(".spend-ring").text()).toContain("$10.00");
    await rows[0].trigger("mouseenter");
    expect(w.get(".spend-ring").text()).toContain("$4.00");
  });
  it("groups standard team key choices by platform and rate", async () => {
    mock.getAvailable.mockResolvedValueOnce([
      { id: 1, platform: "deepseek", subscription_type: "standard", rate_multiplier: 3.2 },
      { id: 2, platform: "minimax", subscription_type: "standard", rate_multiplier: 3.5 },
      { id: 3, platform: "deepseek", subscription_type: "standard", rate_multiplier: 1.2 },
      { id: 4, platform: "deepseek", subscription_type: "subscription", rate_multiplier: 1 },
    ]);
    const w = await workspace("member");
    await button(w, teams.newKey)!.trigger("click");
    await flushPromises();
    expect(w.findAll(".team-fields select option").map(o => o.attributes("value"))).toEqual(["", "3", "1", "2"]);
    w.unmount();
  });
  it("keeps wallets and member management off member screens", async () => {
    const w = await workspace("member");
    expect(button(w, teams.billing)).toBeUndefined();
    expect(button(w, teams.newKey)).toBeDefined();
    await button(w, teams.members)!.trigger("click");
    expect(button(w, teams.edit)).toBeUndefined();
    expect(button(w, teams.invite)).toBeUndefined();
    await button(w, teams.keys)!.trigger("click");
    expect(w.text()).toContain("••••abcd");
    expect(button(w, teams.rotate)).toBeDefined();
    const restricted = await workspace("member", false);
    await button(restricted, teams.keys)!.trigger("click");
    expect(button(restricted, teams.newKey)).toBeUndefined();
    expect(button(restricted, teams.rotate)).toBeUndefined();
    expect(button(restricted, teams.delete)).toBeDefined();
  });
  it("only submits fields for the selected invitation method", async () => {
    const w = await workspace("owner");
    await button(w, teams.invite)!.trigger("click");
    mock.post
      .mockRejectedValueOnce(new Error("重试"))
      .mockResolvedValueOnce({ data: {} });
    const dialog = w.get("[role=dialog]");
    await dialog.get("input[type=email]").setValue("test@example.com");
    await dialog.get("input[value=link]").setValue(true);
    await dialog.get("input[type=number]").setValue("3");
    await dialog.get("form").trigger("submit");
    await flushPromises();
    expect(mock.post.mock.calls[0][1]).toEqual({
      invite_type: "link",
      role: "member",
      max_uses: 3,
      expires_in_hours: 168,
    });
    await dialog.get("input[type=number]").setValue("");
    await dialog.get("input[value=direct]").setValue(true);
    await dialog.get("form").trigger("submit");
    await flushPromises();
    expect(mock.post.mock.calls[1][1]).toMatchObject({
      invite_type: "direct",
      email: "test@example.com",
      max_uses: 1,
    });
  });
  it("uses the member directory and filters names when opening the members tile", async () => {
    const w = await workspace("owner");
    await button(w, teams.showMembers)!.trigger("click");
    const field = w.get('input[type="search"]');
    await field.setValue("万");
    expect(w.get("tbody").text()).toContain("万里");
    expect(w.get("tbody").text()).not.toContain("星河");
    await field.setValue("missing");
    expect(w.text()).toContain(teams.noResults);
  });
  it("opens keys from the overview and clears an empty filter result", async () => {
    const w = await workspace("member");
    await button(w, teams.showKeys)!.trigger("click");
    await w.get('input[type="search"]').setValue("invalid");
    await button(w, teams.clearFilters)!.trigger("click");
    expect(w.get("tbody").text()).toContain("测试");
  });
  it("lets a team admin view the ledger without moving money", async () => {
    const w = await workspace("admin");
    await button(w, teams.billing)!.trigger("click");
    await flushPromises();
    expect(mock.get).toHaveBeenCalledWith("/teams/4/ledger", {
      params: { page: 1 },
    });
    expect(button(w, teams.withdraw)).toBeUndefined();
    expect(button(w, teams.deposit)).toBeUndefined();
    expect(button(w, teams.admin_adjust)).toBeUndefined();
  });
  it("reuses the transaction reference when an owner retries a transfer", async () => {
    const w = await workspace("owner");
    await button(w, teams.addFunds)!.trigger("click");
    mock.post
      .mockRejectedValueOnce(new Error("重试"))
      .mockResolvedValueOnce({ data: {} });
    const form = w.get("[role=dialog] form");
    await form.get("input[type=number]").setValue("7.5");
    for (let i = 0; i < 2; i++) {
      await form.get("input[type=password]").setValue("test");
      await form.trigger("submit");
      await flushPromises();
    }
    const payload = mock.post.mock.calls[0][1];
    expect(payload).toMatchObject({
      amount: 7.5,
      action: "deposit",
      ref_id: expect.any(String),
    });
    expect(mock.post.mock.calls[1]).toEqual(["/teams/4/wallet", payload]);
    expect(mock.refreshUser).toHaveBeenCalledTimes(1);
  });
  it("uses separate admin endpoints and never creates a secret as a platform admin", async () => {
    const w = await workspace("platform");
    expect(mock.get).toHaveBeenCalledWith("/admin/teams/4");
    expect(button(w, teams.newKey)).toBeUndefined();
    expect(button(w, teams.admin_adjust)).toBeDefined();
    await button(w, teams.disable)!.trigger("click");
    await w.get("[role=dialog] form").trigger("submit");
    await flushPromises();
    expect(mock.put).toHaveBeenCalledWith("/admin/teams/4/status", {
      status: "disabled",
    });
  });
});

describe("team shortcuts", () => {
  it("only offers wallet shortcuts to owners and lists memberships in admin mode", async () => {
    const data = {
      pending: 1,
      items: [
        { id: 4, role: "owner", name: "星河", status: "active" },
        { id: 5, role: "admin", name: "协作组", status: "active" },
      ],
    };
    mock.get.mockResolvedValue({ data });
    const w = mount(TeamLinks, {
      props: { tab: "billing" },
      global: {
        plugins: [
          createI18n({
            legacy: false,
            locale: "zh",
            messages: { zh: { teams } },
          }),
        ],
        stubs: { RouterLink: { template: "<a><slot/></a>" } },
      },
    });
    await flushPromises();
    expect(w.text()).toContain("星河");
    expect(w.text()).not.toContain("协作组");
    await w.setProps({ tab: "overview" });
    expect(w.text()).toContain("1 条团队邀请");
    await w.setProps({ tab: "members", userId: 2 });
    await flushPromises();
    expect(mock.get).toHaveBeenLastCalledWith("/admin/teams/shortcuts", {
      params: { user_id: 2 },
    });
    expect(w.text()).toContain("协作组");
    expect(w.text()).toContain("管理员");
  });
});
