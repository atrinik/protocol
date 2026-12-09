#!/usr/bin/env python3
"""Fail closed until a reviewed trusted-publishing release is activated."""

from __future__ import annotations

import json
import hashlib
import re
import tomllib
from pathlib import Path


ROOT = Path(__file__).resolve().parent.parent
PUBLISHING_POLICY = ROOT / "policy" / "rust-crate-publishing.json"
RELEASE_POLICY = ROOT / "policy" / "rust-crate-release.json"
WORKFLOWS = ROOT / ".github" / "workflows"
PUBLISH_WORKFLOW = WORKFLOWS / "publish-crate.yml"
BOOTSTRAP_CHECK = ROOT / "tools" / "check-crate-publication.py"
SOURCE_WORKFLOW = WORKFLOWS / "release.yml"
PACKAGE_SCRIPT = ROOT / "tools" / "package-release.sh"
# SHA-256 of each release workflow after pinned_workflow_digest() replaces every
# pinned action commit (and its version comment) with PINNED_ACTION_PLACEHOLDER.
EXPECTED_SOURCE_WORKFLOW_SHA256 = "c39d250cc35a06fe67f2c326f5e36a4227a824e95f9577217c6ea21a36539a0d"
EXPECTED_PUBLICATION_WORKFLOW_SHA256 = "fd40b1068088817bffc9588dde93c103fd7c0691387d7dd3c93d9968ef77489e"
# The only actions each release workflow may use, always as a full commit pin.
PINNED_ACTIONS = {
    "release.yml": {
        "actions/attest-build-provenance", "actions/checkout", "actions/download-artifact",
        "actions/setup-go", "actions/setup-node", "actions/upload-artifact",
    },
    "publish-crate.yml": {"actions/checkout", "rust-lang/crates-io-auth-action"},
}
# One complete `uses:` line as Dependabot writes it: a 40-hex commit and an
# optional version comment, the only parts it rewrites on an action update.
ACTION_PIN = re.compile(
    r"(?P<prefix> *(?:- )?uses: )(?P<action>[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+(?:/[A-Za-z0-9_./-]+)?)"
    r"@[0-9a-f]{40}(?: # v[0-9]+(?:\.[0-9]+){0,2})?"
)
# Anything shaped like a `uses` key: plain, quoted, spaced or in a flow mapping.
USES_KEY = re.compile(r"""(?:^|[\s{,])["']?uses["']?\s*:""")
PINNED_ACTION_PLACEHOLDER = "PINNED"
EXPECTED_WORKFLOWS = {
    "dependency-review.yml", "pr-title.yml", "release.yml", "validate.yml",
    "publish-crate.yml", "crate-release-reconcile.yml",
}

EXPECTED_FUTURE_POLICY = {
    "status": "reviewed-automatic-publication",
    "authentication": "trusted-publishing",
    "repository_owner": "atrinik",
    "repository": "protocol",
    "workflow_filename": "publish-crate.yml",
    "environment": "crates-io-release",
}

# Shared hosted-runner addresses exhaust GitHub's anonymous API quota, so the
# source job's release catalog reads carry its read-only token, and only there.
SOURCE_READ_TOKEN_STEPS = (
    "Plan the actual source version without write credentials",
    "Prepare every immutable source and crate asset",
)
SOURCE_READ_TOKEN = "\n          GH_READ_TOKEN: ${{ github.token }}\n"
# The preparation step runs package-release.sh, which must hand the token only
# to crate preparation (which strips it before Cargo), not to its other tools.
PACKAGE_SCRIPT_TOKEN_SCOPE = "\ndeclare +x catalog_read_token=${GH_READ_TOKEN-}\nunset GH_READ_TOKEN\n"
PACKAGE_SCRIPT_TOKEN_USE = "\nGH_READ_TOKEN=${catalog_read_token} python3 tools/crate_prepare.py prepare "

FORBIDDEN_WORKFLOW_FRAGMENTS = (
    "CARGO_REGISTRY_BOOTSTRAP_TOKEN",
    "CARGO_REGISTRY_TOKEN",
    "cargo publish",
    "crates-io-auth-action",
    "crates-io-bootstrap",
    "id-token: write",
)


def load_json(path: Path) -> object:
    return json.loads(path.read_text(encoding="utf-8"))


def workflow_permissions(text: str) -> list[str] | None:
    """Entries of the one top-level permissions block; YAML blank lines don't end it."""
    # splitlines() also splits on CR, NEL, U+2028 and U+2029, which YAML parsers
    # may treat as line breaks, so a comment cannot hide a further scope.
    lines = text.splitlines()
    heads = [index for index, line in enumerate(lines) if line.startswith("permissions:")]
    if len(heads) != 1 or lines[heads[0]] != "permissions:":
        return None
    entries = []
    for line in lines[heads[0] + 1:]:
        if line and not line[0].isspace() and not line.startswith("#"):
            break
        if line.strip() and not line.strip().startswith("#"):
            entries.append(line.strip())
    return entries


def pinned_workflow_digest(path: Path) -> str:
    """Require allowlisted full-SHA action pins, then hash the workflow without them.

    Only a `uses:` line that is exactly an allowlisted action at a 40-hex commit
    is normalized, keeping its indentation and action identity. Every other byte
    (permissions, steps, env, run scripts, comments) stays in the hash, so any
    change other than an action commit bump still needs a reviewed re-pin. This is
    a line-text rule, not a YAML parser: a `uses` key spelling USES_KEY does not
    recognise (an escaped quoted key, an explicit `? uses` key) is not normalized,
    so it stays in the hash as written.
    """
    # Decode without newline translation so the hash covers the exact bytes.
    lines = path.read_bytes().decode("utf-8").split("\n")
    allowed = PINNED_ACTIONS[path.name]
    for index, line in enumerate(lines):
        pin = ACTION_PIN.fullmatch(line)
        if pin is None:
            if USES_KEY.search(line):
                raise SystemExit(f"{path.name} must pin each action to a full commit SHA"
                                 f" with at most a '# vX.Y.Z' comment: {line.strip()}")
            continue
        if pin["action"] not in allowed:
            raise SystemExit(f"unreviewed action in {path.name}: {pin['action']}")
        lines[index] = pin["prefix"] + pin["action"] + "@" + PINNED_ACTION_PLACEHOLDER
    return hashlib.sha256("\n".join(lines).encode("utf-8")).hexdigest()


def check_source_read_token(text: str, script: str) -> None:
    start, end = text.find("\n  package:\n"), text.find("\n  attest:\n")
    if start < 0 or end < start:
        raise SystemExit("source package job is missing")
    job = text[start:end]
    if workflow_permissions(text) != ["contents: read"] or "permissions" in job:
        raise SystemExit("source package job must keep the read-only workflow token")
    steps = job.split("\n      - ")[1:]
    carrying = [
        step.partition("\n")[0].removeprefix("name: ")
        for step in steps
        if "\n        env:\n" in step and SOURCE_READ_TOKEN in step
    ]
    # Count the credential as well as the name, so no alias, anchor (including
    # one defined before the job), secret or whole-context dump carries it to
    # another step. Expressions are case-insensitive and allow whitespace.
    expressions = "".join(text[:end].lower().split())
    if (carrying != list(SOURCE_READ_TOKEN_STEPS) or job.count("GH_READ_TOKEN") != len(carrying)
            or expressions.count("github.token") != len(carrying) or "secrets" in job.lower()
            or "tojson(github" in expressions or "github[" in expressions):
        raise SystemExit("source catalog reads must use the read-only token in exactly the planning and preparation steps")
    # Scope the token before the script's first command; only the shebang,
    # set -euo pipefail and comments may precede it. Without the scope lines,
    # the partition leaves the whole script before them, so it fails too.
    before = script.partition(PACKAGE_SCRIPT_TOKEN_SCOPE)[0]
    commands = [line for line in before.splitlines() if line.strip() and not line.lstrip().startswith("#")]
    if (commands != ["set -euo pipefail"] or PACKAGE_SCRIPT_TOKEN_USE not in script
            or script.count("GH_READ_TOKEN") != 3 or script.count("catalog_read_token") != 2):
        raise SystemExit("package-release.sh must pass the read token only to crate preparation")


def main() -> None:
    publishing = load_json(PUBLISHING_POLICY)
    release = load_json(RELEASE_POLICY)
    workspace = tomllib.loads((ROOT / "Cargo.toml").read_text())
    workspace_version = workspace["workspace"]["package"]["version"]
    # The Cargo manifest is the only source of the crate version. Whether a version
    # needs a bump, or may be reused, is decided by crate_prepare.py check-version
    # and by preparation against the owning archive, not by a policy copy.
    manifest = tomllib.loads((ROOT / "crates/atrinik-protocol/Cargo.toml").read_text())
    if manifest["package"].get("publish") != ["crates-io"]:
        raise SystemExit("prepared crate manifest must restrict publish to crates-io")
    if not re.fullmatch(r"[0-9]+\.[0-9]+\.[0-9]+", workspace_version):
        raise SystemExit("crate version must be MAJOR.MINOR.PATCH")
    if tuple(map(int, workspace_version.split("."))) <= tuple(map(int, release["version"].split("."))):
        raise SystemExit("crate version must advance the immutable published version")

    expected_published = {
        key: release[key]
        for key in (
            "version",
            "repository_release",
            "revision",
            "asset",
            "sha256",
        )
    }
    expected = {
        "schema_version": 1,
        "registry": "crates-io",
        "crate": release["name"],
        "published": expected_published,
        "future": EXPECTED_FUTURE_POLICY,
    }
    if publishing != expected:
        raise SystemExit("reviewed Rust registry policy changed")

    if not PUBLISH_WORKFLOW.is_file():
        raise SystemExit("reviewed publication workflow is required")
    # Fence the complete reviewed job/step/permission graph, not substrings that
    # could overlook a YAML placement or expression change. Any edit other than
    # an allowlisted action's commit pin requires changing this anchor and its
    # independent policy review together.
    if pinned_workflow_digest(PUBLISH_WORKFLOW) != EXPECTED_PUBLICATION_WORKFLOW_SHA256:
        raise SystemExit("reviewed publication workflow changed")
    if BOOTSTRAP_CHECK.exists():
        raise SystemExit("one-time bootstrap checker must remain removed")

    workflow_paths = {
        path
        for pattern in ("*.yml", "*.yaml")
        for path in WORKFLOWS.glob(pattern)
    }
    if {path.name for path in workflow_paths} != EXPECTED_WORKFLOWS:
        raise SystemExit("reviewed workflow inventory changed")

    check_source_read_token(SOURCE_WORKFLOW.read_text(encoding="utf-8"),
                            PACKAGE_SCRIPT.read_text(encoding="utf-8"))
    source_workflow_reviewed = pinned_workflow_digest(SOURCE_WORKFLOW) == EXPECTED_SOURCE_WORKFLOW_SHA256
    for workflow in workflow_paths:
        text = workflow.read_text(encoding="utf-8")
        for fragment in FORBIDDEN_WORKFLOW_FRAGMENTS:
            if (workflow == SOURCE_WORKFLOW and fragment == "id-token: write"
                    and source_workflow_reviewed):
                continue
            if workflow != PUBLISH_WORKFLOW and fragment in text:
                raise SystemExit(
                    f"disabled registry capability in {workflow.name}: {fragment}"
                )

    readme = (ROOT / "README.md").read_text(encoding="utf-8")
    guide = (ROOT / "AGENTS.md").read_text(encoding="utf-8")
    required_readme = (
        "The one-use bootstrap workflow",
        "has been removed",
        "reviewed-automatic-publication",
        "crates-io-release",
        "Trusted Publishing",
    )
    required_guide = (
        "Trusted Publishing",
        "crates-io-release",
        "short-lived token",
    )
    for fragment in required_readme:
        if fragment not in readme:
            raise SystemExit(f"missing Rust registry README contract: {fragment}")
    for fragment in required_guide:
        if fragment not in guide:
            raise SystemExit(f"missing Rust registry agent contract: {fragment}")


if __name__ == "__main__":
    main()
