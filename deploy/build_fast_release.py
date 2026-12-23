#!/usr/bin/env python3
"""Build a native, application-only image from a fixed Git commit. Never deploy."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import time

import fast_deploy
from fast_deploy import digest, require, run, save

REVIEWED_MIGRATIONS = {
    "265_account_manual_quality_tests.sql": "7362b1b5332002b100874959d6d907668da32673eb7db9f2ef1514a84a271248",
    "266_batch_image_subscription_billing.sql": "3a17ddfa015fe3ad596d22218d8a1108d8db38eedd9082e1f0e76011ae270542",
    "267_group_long_context_pricing.sql": "deebc9fbd0ed085dc539a14ecf12a937a16ffa1f2660116fad3642e4a6a00f9b",
    '268_enable_gemini_image_generation_groups.sql': '87267be7ab657173768989e2b0b105c5569c5930a7f1ed124f4cf81e5198297c',
    '269_scoped_admin_api_keys.sql': '03445774e2dfad32da9e23279193d1bca02953896bc3d3b8a87ba0b36b6ed577',
    '270_group_image_count_billing.sql': 'a872dde339b19f311feb5fa6fd85c8ff7b11d69794c35a18e2086d9846b3499c',
    '271_mcp_oauth.sql': '751a1dcee6108afcecbd580b6e3140cca3480853fecd2174861b02f3a71e54a1',
    '272_default_openai_api_key_long_context_billing.sql': 'cfdc704c27c2ed38c164a9799201bfec4160fe7200daa96a0665f2777a51cdc5',
    '273_affiliate_ledger_operation_id.sql': '3823bfea5f64feb58f5fcebc341c6877eaefc97834b4cd652c8e83ad08ed78da',
    "274_add_usage_logs_api_key_cost_index_notx.sql": "94f124c3e50405f7b75746885111a4f662c331985a697de46fe946a17ff1f7d9",
    "275_openai_cache_write_ttl.sql": "532551ce7aee86b2ee0a78d397d422424ceed4051e31d5f542277c80c21b8b98",
    "276_group_force_openai_ultrafast.sql": "d78e605d4fc2038c57f620dff398022823a850ea8994b129b50774ac49e20af1",
    "277_group_usage_rollup_nonblocking_build.sql": "5b6e9b57f9b354a96c6870185c034db8adc7def944efcddf654e39cd97770718",
    "278_channel_pricing_ultrafast_multiplier.sql": "458752b3523254ee60ab4a821261ab64df9216a6f208c1960e7b816f8c7cfd1d",
    "279_daily_checkin.sql": "f21303c10a07b84c4fcac3c38e082c722eee2189c67823345918a21bbd1eedd2",
    "280_channel_monitor_v2_idle_probes.sql": "7b12727b791f2512a514f0b336a8c2d0e92ead6a0d97d2d43101f39d8dcc4e47",
    "281_checkin_milestones.sql": "2af833228fd41453317a8be53c7d5002d1fbcb4876619d04f1f0510f5d7dd45c",
    "282_daily_gift_boxes.sql": "3dbce6e7e2b637e0200fc8989cb45e92159c49357be2c4116822eb9ee0280077",
    "283_channel_probe_last_attempt.sql": "ee0e21ca30ec0687e9549b1804bbd22d4442a96fb9ea33368c893d2f8664f59d",
    "284_daily_mystery_boxes.sql": "cf309835b815bd833bd17cf4bcef7c79a57a2fad6f585e2846dfd12d1832a5a7",
    "285_daily_surprise_tiers.sql": "b8a569b6f0231a136a01c24d863f35dc17944afc3a1053d45120d6a9defa5646",
    "286_api_key_billing_source.sql": "238d057d33a682563454fcce8df2e36cf2b7dc1edac1712a4e8031664d7cccee",
    "286_batch_daily_reset_generation.sql": "73cf088a6c11beea141b2d836ee5c164fc46808466a0a056621a1ed636329416",
    "287_capture_paid_subscription_routes.sql": "1a8d651504b43a3c7fa4d97cad9846abdc3ce99cf4cae73f8b964363b7e30a92",
    "287_legacy_checkout_routes.sql": "6da13d34e4188cfb6534a795e3192d9a84043bc829adb42f8fa8e15ee0611bf2",
    "287_migrate_platform_subscription_allowances.sql": "921fcd43fe4d7aedd0365a5f7d6abd8688434aa244ec899fd0cb88789b758ea5",
    "288_restore_paid_subscription_routes.sql": "0bb2d6a4bb02b5dbc3f2ab4d71a9939376038fc0c53341b7e0bf78bc31a1fe13",
    "289_billing_source_auth_cache_invalidation.sql": "fe3d566f3dfe4b337281da697abec333e33828f61309c32d6c84f685426b1d4b",
    "290_api_key_selected_subscription.sql": "c759b32cfec191908acb5ba27d4407a305e71e943fdb96a61a58bb9042f3314d",
    "291_ollama_cloud_channel_monitor_provider.sql": "6d5c11e66f256cda8bd9faa0ae57cf30f06f62beb9341490a54e81e93c81cf5c",
    "292_membership.sql": "d93ad8bb17d23e009b9314008e60a914bf387171145cc0678f0666c94ce644b6",
    "293_membership_black_gold.sql": "1a1dd33123778f0ca0974b8a98ceadbc8a2f4cb7d3776adba86eace3a0768df1",
    "294_checkin_makeup.sql": "e6390c9470aca76fc2898616ded114e31973531f9f3f9de3e4806f87c8672272",
    "295_daily_mystery_box_cap.sql": "80d55f3c2c2dacc33b20e8e29cd77e185301434c2125833103c702dffe012ebf",
    "296_membership_paid_bonus.sql": "6032492138f87af342d94428a117c8c7fb812be944853c4a9787258070693a89",
    "297_account_cache_filter.sql": "e8d1d5b41e06bd0fb5a2b83632a8c2bb17ded8f1a2d41758092d1196fcaca578",
    "298_usage_log_force_cache_billing_marker.sql": "e6e517a6652ca5d8031bc7f3bc345eb41c05c9b4fe502cf10a0ccbdc3dc59b29",
    "299_rolling_cache_filter.sql": "6a374b237cf5f4a40f9b6fc08f3137364d342b22663989db0591702830c5d84c",
    "300_cache_filter_line_window_notx.sql": "7681d767bfc7bd381f5c647216816fd3da401be1339d0e70491aa16601948a5a",
    "301_team_collaboration.sql": "274174d08add549fc1a99302fdc300bed16a7c6d8d8728878038f9d32fe186a4",
    "302_team_keys_index_notx.sql": "b281d96260e66c3321c9be42993b70ff161b77440652572c305125af7d879182",
    "303_activity_campaigns.sql": "810a7de81af6fcc03647906ec06231318fe733322e5fa974d88be89a8463435e",
    "304_activity_members_and_grants.sql": "e3db11dd6fdae4026ef8c4ecf9115ddc42c3167cfddcf0a3fc14bda81c930153",
    "305_activity_api_key_funding.sql": "50a0abd864e384e61d872851d233902893f2f4442b77b45bccd1ea58472ee21e",
    "306_activity_visibility.sql": "da9bd310a48dabd18699790090a7518fe8bd47ce02982a940bac1b2f8d11f375",
    "307_usage_call_source.sql": "e50f3d25495b580fd74c1e724685daff02e546fb293ba38fde803186e8e42b23",
    "308_activity_daily_budget.sql": "dc615cca8db837f3157d07756589e2b0d60b6ce1b9f2e0dd3b1774880c85ddf3",
    "309_activity_freeze_warnings.sql": "478e8a0ea52cbf914bfe47d8953d76c49c33347e534d6c14a458cd084d0e8a25",
    "310_call_risk_reviews.sql": "cf391e2a57dfff361fd9305bd6535c0bb0b3d22b9261080ddf7f7af2d445cf21",
}
REVIEWED_RUNNER_FILES = {
    "backend/internal/repository/migrations_runner.go": "3d9dcfc98b5feecc6d78ba9f6f07162250f0cd37dd2f30280709bed5d8e90754",
    "backend/internal/repository/migrations_runner_api_key_cost_index_test.go": "1636b9df280e09943a9ff49064f943a0f57845d099ebed5f3c9b2a16b70a1494",
}
ROLLBACK_CHECK = "backend/migrations/rollback/266_batch_image_subscription_billing_check.sql"
CAPTURE_PROTOCOL_FILES = {
    "backend/pkg/pluginapi/README.md", "backend/pkg/pluginapi/docs/ui-bridge.md",
    "backend/pkg/pluginapi/v1/manifest.schema.json", "backend/pkg/pluginapi/v1/plugin.proto",
    "backend/pkg/pluginapi/v1/plugin.pb.go", "backend/pkg/pluginapi/v1/plugin_grpc.pb.go",
}


def git(repo, *args):
    return run("git", "-C", str(repo), *args).decode().strip()


def protected(path):
    # Migration test sources do not run in the deployed application.
    if path.startswith("backend/migrations/") and path.endswith("_test.go"):
        return False
    # Fail closed on dependencies/protocol/runtime changes; these need review.
    return (path in ("Dockerfile", "backend/go.mod", "backend/go.sum") or
            path.startswith(("backend/migrations/", "backend/pkg/pluginapi/",
                             "backend/internal/repository/migrations_runner",
                             "deploy/codex-lb-cookie-pin/", "deploy/auth-browser/",
                             "deploy/docker-entrypoint", "deploy/client-identity/")))


def check_contract(repo, previous, commit, review=None):
    changed = git(repo, "diff", "--no-renames", "--name-only", previous, commit).splitlines()
    if fast_deploy.ALLOWANCE_MIGRATION in changed:
        require(previous == fast_deploy.SUBSCRIPTION_BRIDGE_SOURCE,
                "platform subscription migration requires the verified billing bridge as its previous release")
    blocked = [p for p in changed if protected(p)]
    if review is None:
        require(not blocked, "special deployment required: " + ", ".join(blocked))
        return
    require(review.get("status") == "approved" and review.get("source") == commit and
            review.get("previous_source") == previous and review.get("changed_paths") == changed,
            "special build review does not match the complete source diff")
    require(all(isinstance(review.get(k), str) and review[k].strip() for k in ("reviewed_by", "evidence")),
            "special build review requires reviewer and evidence")
    if "reviewed_files" in review:
        # This maintenance path builds reviewed inputs; prepare still requires every SQL checksum applied.
        allowed = {"Dockerfile", "backend/go.mod", "backend/go.sum", ROLLBACK_CHECK} | CAPTURE_PROTOCOL_FILES | set(REVIEWED_RUNNER_FILES) | {
            "backend/migrations/" + name for name in REVIEWED_MIGRATIONS}
        files = review["reviewed_files"]
        require(isinstance(files, dict) and set(files) == set(blocked) and set(blocked) <= allowed,
                "special build requires exact reviewed dependency/migration files")
        for path in blocked:
            content = run("git", "-C", str(repo), "show", commit + ":" + path)
            require(files[path] == hashlib.sha256(content).hexdigest(), "reviewed file checksum differs: " + path)
            if path in REVIEWED_RUNNER_FILES:
                require(files[path] == REVIEWED_RUNNER_FILES[path], "unreviewed migration runner content: " + path)
            if path.startswith("backend/migrations/"):
                expected = ("6288f716ceace7816f76015b38f743c927fd678f97cdd3d99801f661953a9630"
                            if path == ROLLBACK_CHECK else REVIEWED_MIGRATIONS.get(Path(path).name))
                require(hashlib.sha256(content.strip()).hexdigest() ==
                        expected and
                        not git(repo, "ls-tree", "--name-only", previous, "--", path),
                        "only the exact reviewed new migration or rollback check is supported")
        return
    require(set(blocked) <= {"Dockerfile", "backend/go.mod"}, "special build cannot change migrations, plugins or dependencies")
    # This exception only permits a reviewed Go patch; runtime layers still come from the old image.
    old = run("git", "-C", str(repo), "show", previous + ":backend/go.mod")
    new = run("git", "-C", str(repo), "show", commit + ":backend/go.mod")
    versions = [re.search(rb"(?m)^go ([0-9]+)\.([0-9]+)\.([0-9]+)$", data) for data in (old, new)]
    require(all(versions), "Go patch review requires three-part toolchain versions")
    before, after = versions
    require(before.groups()[:2] == after.groups()[:2] and int(after[3]) >= int(before[3]) and
            old.replace(before[0], after[0], 1) == new, "special build only permits a Go patch version change")
    old_docker = run("git", "-C", str(repo), "show", previous + ":Dockerfile")
    new_docker = run("git", "-C", str(repo), "show", commit + ":Dockerfile")
    versions = [b".".join(match.groups()) for match in (before, after)]
    require(old_docker.replace(b"ARG GOLANG_IMAGE=golang:" + versions[0] + b"-alpine\n",
                               b"ARG GOLANG_IMAGE=golang:" + versions[1] + b"-alpine\n", 1) == new_docker,
            "special build only permits the matching Dockerfile Go patch")


def deployment_version(source_version, commit):
    version = source_version.strip().removeprefix("v")
    require(re.fullmatch(r"(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)"
                         r"(?:-[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?"
                         r"(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?", version), "invalid source version")
    # Keep the release ordering used by plugin compatibility checks.
    return version + ("." if "+" in version else "+") + "fast." + commit[:12]


BUILD_CGROUP = "/sub2api.slice/sub2api-build.slice"


def limited_build_options(parent):
    if not parent:
        return []
    require(parent == BUILD_CGROUP, "unexpected build cgroup")
    require(not any(os.environ.get(k) for k in ("DOCKER_HOST", "DOCKER_CONTEXT", "BUILDX_BUILDER"))
            and os.environ.get("DOCKER_BUILDKIT", "1") == "1", "managed build requires local default Docker")
    endpoint = run("docker", "context", "inspect", "--format", "{{.Endpoints.docker.Host}}").decode().strip()
    info = json.loads(run("docker", "info", "--format", "{{json .}}"))
    builders = [json.loads(line) for line in run("docker", "buildx", "ls", "--format", "{{json .}}").splitlines()]
    default = [builder for builder in builders if builder.get("Name") == "default"]
    require(endpoint.startswith("unix://") and info["OSType"] == "linux" and info["CgroupVersion"] == "2"
            and default and all(builder.get("Driver") == "docker" for builder in default),
            "local cgroup v2 Docker builder required")
    group = run("systemctl", "show", "sub2api-build.slice", "--property=ControlGroup", "--value").decode().strip()
    require(group == parent, "build slice is not active")
    path = Path("/sys/fs/cgroup" + group)
    memory, swap = (path / "memory.max").read_text().strip(), (path / "memory.swap.max").read_text().strip()
    cpu = (path / "cpu.max").read_text().split()
    require(memory.isdigit() and 0 < int(memory) <= 6 * 1024**3 and swap == "0"
            and len(cpu) == 2 and all(v.isdigit() for v in cpu) and 0 < int(cpu[0]) <= 2 * int(cpu[1]),
            "build resource budget missing or too large")
    # BuildKit RUN containers inherit this slice, not the Python client's cgroup.
    return ["--builder", "default", "--cgroup-parent", parent]


def build(args):
    repo, output = Path(args.repo).resolve(), Path(args.output).resolve()
    for ref in (args.commit, args.previous):
        require(re.fullmatch(r"[0-9a-f]{40}", ref), "full Git commit required")
        require(git(repo, "rev-parse", ref + "^{commit}") == ref, "commit not found")
    review = None
    if getattr(args, "special_review", None):
        path = Path(args.special_review)
        require(not path.is_symlink() and path.stat().st_uid == os.geteuid() and
                path.stat().st_mode & 0o077 == 0, "private special build review required")
        review = json.loads(path.read_bytes())
        require(isinstance(review, dict), "invalid special build review")
    check_contract(repo, args.previous, args.commit, review)
    limits = limited_build_options(getattr(args, "cgroup_parent", None))
    require(repo not in output.parents, "build artifacts belong outside the repository")
    for image in (args.node_image, args.go_image):
        require(re.fullmatch(r"[^\s]+@sha256:[0-9a-f]{64}", image), "pin build images by digest")
    base = json.loads(run("docker", "image", "inspect", args.runtime))[0]
    require(base["Os"] == "linux" and base["Architecture"] in ("amd64", "arm64"), "unsupported runtime")
    arch = base["Architecture"]
    require(run("docker", "info", "--format", "{{.Architecture}}").strip().decode() in
            ({"amd64": ("amd64", "x86_64"), "arm64": ("arm64", "aarch64")}[arch]), "native builds only")
    output.mkdir(mode=0o700, parents=False, exist_ok=False)
    fast_deploy.ERROR_LOG = output / "command-errors.log"
    source = output / "source"
    source.mkdir()
    run("git", "-C", str(repo), "archive", "--output=" + str(output / "source.tar"), args.commit)
    run("tar", "-xf", str(output / "source.tar"), "-C", str(source))
    image = "sub2api:fast-" + args.commit + "-" + str(time.time_ns())
    builder = image + "-build"
    runtime = image + "-base"
    run("docker", "tag", base["Id"], runtime)
    version = deployment_version((source / "backend/cmd/server/VERSION").read_text(), args.commit)
    with (output / "build.log").open("wb") as log:
        run("docker", "build", *limits, "--progress=plain", "--target", "backend-builder",
            "--build-arg", "NODE_IMAGE=" + args.node_image, "--build-arg", "GOLANG_IMAGE=" + args.go_image,
            "--build-arg", "TARGETOS=linux", "--build-arg", "TARGETARCH=" + arch,
            "--build-arg", "VERSION=" + version, "--build-arg", "COMMIT=" + args.commit,
            "--build-arg", "DATE=" + time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
            "-t", builder, str(source), timeout=3600, stdout=log, merge_stderr=True)
        builder_id = json.loads(run("docker", "image", "inspect", builder))[0]["Id"]
        run("docker", "build", *limits, "--progress=plain", "-f", str(Path(__file__).with_name("FastRuntime.Dockerfile")),
            "--build-arg", "BUILDER=" + builder, "--build-arg", "RUNTIME=" + runtime,
            "--build-arg", "COMMIT=" + args.commit, "--build-arg", "VERSION=" + version,
            "-t", image, str(source), timeout=1800, stdout=log, merge_stderr=True)
    candidate = json.loads(run("docker", "image", "inspect", image))[0]
    require(json.loads(run("docker", "image", "inspect", builder))[0]["Id"] == builder_id and
            json.loads(run("docker", "image", "inspect", runtime))[0]["Id"] == base["Id"], "build input tag changed")
    require(candidate["RootFS"]["Layers"][:len(base["RootFS"]["Layers"])] == base["RootFS"]["Layers"],
            "runtime layers changed")
    for key in ("Env", "User", "WorkingDir", "Entrypoint", "Cmd", "Healthcheck"):
        require(candidate["Config"].get(key) == base["Config"].get(key), "runtime config changed: " + key)
    version_output = run("docker", "run", "--rm", "--network", "none", "--entrypoint", "/app/sub2api", image, "-version")
    require(args.commit.encode() in version_output, "binary commit mismatch")
    binary = run("docker", "run", "--rm", "--network", "none", "--entrypoint", "sha256sum", image, "/app/sub2api").decode().split()[0]
    container = run("docker", "create", builder).decode().strip()
    try:
        run("docker", "cp", container + ":/app/backend/internal/web/dist", str(output / "frontend"))
    finally:
        run("docker", "rm", container)
    assets = {"/" + p.relative_to(output / "frontend").as_posix(): digest(p)
              for p in (output / "frontend/assets").rglob("*") if p.is_file()}
    require(assets, "missing embedded assets")
    migrations = {p.name: hashlib.sha256(p.read_bytes().strip()).hexdigest()
                  for p in (source / "backend/migrations").glob("*.sql")}
    save(output / "artifact.json", {
        "format": 1, "source": args.commit, "previous_source": args.previous,
        "image": image, "image_id": candidate["Id"], "base_image_id": base["Id"],
        "architecture": arch, "binary_sha256": binary, "assets": assets, "migrations": migrations,
        "builder_id": builder_id, "node_image": args.node_image, "go_image": args.go_image,
        "source_archive_sha256": digest(output / "source.tar"),
        "build_log_sha256": digest(output / "build.log"), "runtime_dockerfile_sha256": digest(Path(__file__).with_name("FastRuntime.Dockerfile")),
        "special_review": review,
    })
    print(str(output / "artifact.json"))


if __name__ == "__main__":
    import os
    os.umask(0o077)
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("repo", "output", "commit", "previous", "runtime", "node-image", "go-image"):
        parser.add_argument("--" + name, required=True)
    parser.add_argument("--cgroup-parent", choices=[BUILD_CGROUP])
    parser.add_argument("--special-review", help="private approved review bound to the full diff and reviewed file checksums")
    build(parser.parse_args())
