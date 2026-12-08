#!/usr/bin/env python3
"""Check that each release workflow action pin is the commit of its upstream tag.

check-crate-release-policy.py hashes release.yml and publish-crate.yml with
every allowlisted action commit replaced by a placeholder, so a commit update
keeps the reviewed digest. GitHub also resolves commits that exist only in a
fork of an action repository under the upstream name, so that digest alone
does not tie a pinned commit to the upstream action. This check does: every
`uses: OWNER/REPO@COMMIT # vX.Y.Z` line must name a full release tag, and
`git ls-remote` on https://github.com/OWNER/REPO must resolve that tag (peeled
when annotated) to exactly COMMIT. A floating major or minor tag such as `v8`
moves with each upstream release, so the comment must be a full `vX.Y.Z`.

It needs the network. Protocol validation in CI runs it as is and fails closed;
`--allow-offline` (local tools/validate.sh) skips the remaining lookups when git
cannot get an answer from GitHub (DNS, connection, TLS or HTTP error, timeout).
The comment rules are checked first and fail even then.
"""

from __future__ import annotations

import argparse
import importlib.util
import os
import re
import subprocess
import sys
import tempfile
from pathlib import Path


ROOT = Path(__file__).resolve().parent.parent
WORKFLOWS = ROOT / ".github" / "workflows"
GIT_TIMEOUT_SECONDS = 60


def _load_release_policy():
    path = Path(__file__).resolve().with_name("check-crate-release-policy.py")
    spec = importlib.util.spec_from_file_location("check_crate_release_policy", path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


_POLICY = _load_release_policy()
# The release workflows and the `uses` key spellings come from the digest check,
# so every pin it normalizes is one this check resolves.
RELEASE_WORKFLOWS = tuple(sorted(_POLICY.PINNED_ACTIONS))
USES_KEY = _POLICY.USES_KEY
# The digest check's pin form with the version comment required and complete.
TAG_PIN = re.compile(
    r" *(?:- )?uses: (?P<action>(?P<repository>[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)(?:/[A-Za-z0-9_./-]+)?)"
    r"@(?P<commit>[0-9a-f]{40}) # (?P<tag>v[0-9]+\.[0-9]+\.[0-9]+)"
)


class Unreachable(Exception):
    """git could not reach the remote at all (DNS, connection, TLS or HTTP error)."""


def workflow_pins(path: Path) -> tuple[list[tuple[int, re.Match[str]]], list[str]]:
    pins, problems = [], []
    for number, line in enumerate(path.read_text(encoding="utf-8").split("\n"), start=1):
        if not USES_KEY.search(line):
            continue
        pin = TAG_PIN.fullmatch(line)
        if pin is None or any(part in {".", ".."} for part in pin["repository"].split("/")):
            problems.append(f"{path.name}:{number}: pin the action to a full commit SHA followed by"
                            f" its upstream release as '# vX.Y.Z': {line.strip()}")
            continue
        pins.append((number, pin))
    return pins, problems


def git_environment(workdir: str) -> dict[str, str]:
    # Ask the public upstream URL exactly as written: no repository, global or
    # system configuration (insteadOf rewrites, credential helpers, the checkout
    # token) and no prompt for a repository that does not exist: an empty
    # GIT_ASKPASS also stops git from falling back to a desktop's SSH_ASKPASS.
    # An explicit GIT_DIR that does not exist turns off repository discovery, so
    # no repository enclosing the working directory applies its configuration,
    # and the C locale keeps the "unable to access" message untranslated.
    environment = {key: value for key, value in os.environ.items()
                   if not key.startswith("GIT_") and key != "SSH_ASKPASS"}
    environment.update(GIT_CONFIG_NOSYSTEM="1", GIT_CONFIG_GLOBAL=os.devnull, GIT_TERMINAL_PROMPT="0",
                       GIT_ASKPASS="", GIT_DIR=os.path.join(workdir, "no-repository"), LC_ALL="C", LANGUAGE="")
    return environment


def resolve_tag(repository: str, tag: str, workdir: str) -> str | None:
    """Return the commit refs/tags/<tag> resolves to upstream, or None when it is absent."""
    url = f"https://github.com/{repository}"
    ref = f"refs/tags/{tag}"
    try:
        result = subprocess.run(
            ["git", "ls-remote", url, ref, ref + "^{}"],
            cwd=workdir, env=git_environment(workdir), capture_output=True, text=True,
            timeout=GIT_TIMEOUT_SECONDS, check=False,
        )
    except subprocess.TimeoutExpired as error:
        raise Unreachable(f"git ls-remote {url} timed out") from error
    if result.returncode != 0:
        message = result.stderr.strip() or f"git ls-remote exited {result.returncode}"
        if "unable to access" in result.stderr:
            raise Unreachable(message)
        raise RuntimeError(f"git ls-remote {url}: {message}")
    # Patterns match ref name tails (refs/heads/refs/tags/<tag> matches too), so
    # read only the exact tag and its peeled commit, preferring the peeled one.
    refs = dict(reversed(line.split("\t", 1)) for line in result.stdout.splitlines() if "\t" in line)
    return refs.get(ref + "^{}", refs.get(ref))


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__.partition("\n")[0])
    parser.add_argument("--allow-offline", action="store_true",
                        help="skip the upstream lookups (and pass) when GitHub cannot be reached")
    arguments = parser.parse_args(argv)

    problems: list[str] = []
    pins: dict[tuple[str, str], list[tuple[str, int, str]]] = {}
    for name in RELEASE_WORKFLOWS:
        found, invalid = workflow_pins(WORKFLOWS / name)
        problems += invalid
        for number, pin in found:
            pins.setdefault((pin["repository"], pin["tag"]), []).append((name, number, pin["commit"]))

    with tempfile.TemporaryDirectory(prefix="atrinik-action-tag-pins-") as workdir:
        for (repository, tag), uses in sorted(pins.items()):
            try:
                resolved = resolve_tag(repository, tag, workdir)
            except Unreachable as error:
                if not arguments.allow_offline:
                    problems.append(f"cannot verify {repository} {tag}: {error}")
                    continue
                print(f"skipped the upstream action tag check, GitHub is unreachable: {error}",
                      file=sys.stderr)
                break
            except RuntimeError as error:
                problems.append(f"cannot verify {repository} {tag}: {error}")
                continue
            for name, number, commit in uses:
                if resolved is None:
                    problems.append(f"{name}:{number}: {repository} has no tag {tag} upstream")
                elif resolved != commit:
                    problems.append(f"{name}:{number}: {repository}@{commit} is not {tag},"
                                    f" which upstream resolves to {resolved}")

    for problem in problems:
        print(problem, file=sys.stderr)
    return 1 if problems else 0


if __name__ == "__main__":
    sys.exit(main())
