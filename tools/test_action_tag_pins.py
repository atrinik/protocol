#!/usr/bin/env python3
"""Tests for check-action-tag-pins.py against a fake `git ls-remote`."""

from __future__ import annotations

import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile
import unittest


SOURCE_ROOT = Path(__file__).resolve().parent.parent
PIN = re.compile(r"uses: ([^@\s]+)@([0-9a-f]{40}) # (v[0-9.]+)\n")
CHECKOUT_PIN = re.compile(r"uses: actions/checkout@([0-9a-f]{40}) # (v[0-9.]+)\n")
FAKE_GIT = """#!{python}
import json, os, sys
state = json.load(open(os.environ["FAKE_GIT_STATE"]))
with open(state["log"], "a") as log:
    log.write(json.dumps({{"argv": sys.argv[1:], "cwd": os.getcwd(),
                          "git_dir_exists": os.path.exists(os.environ.get("GIT_DIR", "")),
                          "env": {{k: v for k, v in os.environ.items()
                                  if k.startswith("GIT_") or k in ("LC_ALL", "LANGUAGE", "SSH_ASKPASS")}}}}) + "\\n")
if sys.argv[1:2] != ["ls-remote"] or len(sys.argv) < 4:
    sys.exit("fake git: unexpected arguments")
url, patterns = sys.argv[2], sys.argv[3:]
remote = state["remotes"].get(url)
if remote == "unreachable":
    sys.exit(f"fatal: unable to access '{{url}}/': Could not resolve host: github.com")
if remote is None:
    sys.exit("fatal: could not read Username for 'https://github.com': terminal prompts disabled")
# Like git, a pattern matches any ref whose name ends with it at a '/' boundary.
for commit, ref in remote:
    if any(("/" + ref).endswith("/" + pattern) for pattern in patterns):
        print(f"{{commit}}\\t{{ref}}")
"""


class ActionTagPinTests(unittest.TestCase):
    def setUp(self) -> None:
        self.temporary = tempfile.TemporaryDirectory(prefix="atrinik-protocol-action-tags-")
        self.root = Path(self.temporary.name) / "repository"
        for relative in (
            "tools/check-action-tag-pins.py",
            "tools/check-crate-release-policy.py",
            ".github/workflows/release.yml",
            ".github/workflows/publish-crate.yml",
        ):
            target = self.root / relative
            target.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(SOURCE_ROOT / relative, target)
        self.workflows = self.root / ".github" / "workflows"
        bin_dir = Path(self.temporary.name) / "bin"
        bin_dir.mkdir()
        git = bin_dir / "git"
        git.write_text(FAKE_GIT.format(python=sys.executable), encoding="utf-8")
        git.chmod(0o755)
        self.path = f"{bin_dir}{os.pathsep}{os.environ.get('PATH', '')}"
        self.state = Path(self.temporary.name) / "state.json"
        self.log = Path(self.temporary.name) / "git.log"
        # Upstream as it is today: every pinned tag names its pinned commit.
        self.remotes: dict[str, object] = {}
        for name in ("release.yml", "publish-crate.yml"):
            for action, commit, tag in PIN.findall(self.read(name)):
                refs = self.remotes.setdefault(f"https://github.com/{action}", [])
                if [commit, f"refs/tags/{tag}"] not in refs:
                    refs.append([commit, f"refs/tags/{tag}"])

    def tearDown(self) -> None:
        self.temporary.cleanup()

    def read(self, name: str) -> str:
        return (self.workflows / name).read_text(encoding="utf-8")

    def write(self, name: str, text: str) -> None:
        (self.workflows / name).write_text(text, encoding="utf-8")

    def checkout(self) -> tuple[str, str]:
        commit, tag = CHECKOUT_PIN.search(self.read("release.yml")).groups()
        return commit, tag

    def run_check(self, *arguments: str) -> subprocess.CompletedProcess[str]:
        self.state.write_text(json.dumps({"remotes": self.remotes, "log": str(self.log)}), encoding="utf-8")
        self.log.write_text("", encoding="utf-8")
        environment = dict(os.environ, PATH=self.path, FAKE_GIT_STATE=str(self.state),
                           GIT_CONFIG_PARAMETERS="'url.https://example.invalid/.insteadof=https://github.com/'",
                           GIT_DIR=str(self.root / ".git"), GIT_ASKPASS="/bin/false", SSH_ASKPASS="/bin/false")
        return subprocess.run(
            [sys.executable, "tools/check-action-tag-pins.py", *arguments],
            cwd=self.root, env=environment, check=False, capture_output=True, text=True,
        )

    def calls(self) -> list[dict]:
        return [json.loads(line) for line in self.log.read_text(encoding="utf-8").splitlines()]

    def assert_rejected(self, result: subprocess.CompletedProcess[str], expected: str) -> None:
        self.assertEqual(result.returncode, 1, result.stderr)
        self.assertIn(expected, result.stderr)

    def test_pins_matching_their_upstream_tags_pass(self) -> None:
        result = self.run_check()
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stderr, "")
        calls = self.calls()
        # One lookup per action and tag, at the upstream URL, asking for the tag
        # and its peeled commit, with no inherited git configuration.
        self.assertEqual(sorted(call["argv"][1] for call in calls), sorted(self.remotes))
        for call in calls:
            tag = call["argv"][2]
            self.assertEqual(call["argv"], ["ls-remote", call["argv"][1], tag, tag + "^{}"])
            self.assertRegex(tag, r"^refs/tags/v[0-9]+\.[0-9]+\.[0-9]+$")
            git_dir = Path(call["env"].pop("GIT_DIR"))
            self.assertEqual(call["env"], {"GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_GLOBAL": os.devnull,
                                           "GIT_TERMINAL_PROMPT": "0", "GIT_ASKPASS": "",
                                           "LC_ALL": "C", "LANGUAGE": ""})
            # A GIT_DIR that does not exist, beside no repository: discovery is off.
            self.assertEqual(git_dir.parent.resolve(), Path(call["cwd"]).resolve())
            self.assertFalse(call["git_dir_exists"])
            self.assertFalse(Path(call["cwd"]).resolve().is_relative_to(self.root.resolve()))

    def test_an_enclosing_repository_cannot_redirect_the_lookup(self) -> None:
        # Real git, run where the temporary directory lies inside a repository
        # whose configuration rewrites GitHub to a local repository. The lookup
        # must still go to GitHub, which the proxy makes unreachable, so the
        # test needs no network.
        enclosing = Path(self.temporary.name) / "enclosing"
        fork = Path(self.temporary.name) / "fork"
        for command in (
            ["git", "init", "--quiet", str(enclosing)],
            ["git", "init", "--quiet", "--bare", str(fork / "actions" / "checkout")],
            ["git", "-C", str(enclosing), "config", f"url.{fork}/.insteadOf", "https://github.com/"],
        ):
            # Never inherit GIT_DIR and the like (set under git hooks or rebase -x),
            # which would point these commands at the developer's own repository.
            setup = {key: value for key, value in os.environ.items() if not key.startswith("GIT_")}
            subprocess.run(command, check=True, capture_output=True,
                           env=dict(setup, GIT_CONFIG_NOSYSTEM="1", GIT_CONFIG_GLOBAL=os.devnull))
        (enclosing / "tmp").mkdir()
        environment = dict(os.environ, TMPDIR=str(enclosing / "tmp"), https_proxy="http://127.0.0.1:9",
                           HTTPS_PROXY="http://127.0.0.1:9", no_proxy="", NO_PROXY="")
        result = subprocess.run([sys.executable, "tools/check-action-tag-pins.py"], cwd=self.root,
                                env=environment, check=False, capture_output=True, text=True)
        self.assert_rejected(result, "cannot verify actions/checkout")
        self.assertIn("https://github.com/actions/checkout", result.stderr)
        self.assertNotIn(str(fork), result.stderr)

    def test_rejects_a_commit_that_is_not_the_tag(self) -> None:
        commit, tag = self.checkout()
        self.remotes["https://github.com/actions/checkout"] = [["1" * 40, f"refs/tags/{tag}"]]
        result = self.run_check()
        self.assert_rejected(result, f"actions/checkout@{commit} is not {tag}, which upstream resolves to {'1' * 40}")
        # Both release workflows pin checkout, and each pin is reported.
        self.assertIn("release.yml:", result.stderr)
        self.assertIn("publish-crate.yml:", result.stderr)

    def test_rejects_a_commit_that_exists_only_in_a_fork(self) -> None:
        action = "rust-lang/crates-io-auth-action"
        original = self.read("publish-crate.yml")
        _, commit, tag = next(pin for pin in PIN.findall(original) if pin[0] == action)
        fork_commit = "f" * 40
        # The fork tags its commit; the upstream has no such tag, or tags another commit.
        self.remotes[f"https://github.com/someone/{action.split('/')[1]}"] = [[fork_commit, "refs/tags/v99.0.0"],
                                                                         [fork_commit, f"refs/tags/{tag}"]]
        for comment, expected in (
            ("v99.0.0", f"{action} has no tag v99.0.0 upstream"),
            (tag, f"{action}@{fork_commit} is not {tag}, which upstream resolves to {commit}"),
        ):
            with self.subTest(comment=comment):
                self.write("publish-crate.yml", original.replace(f"{commit} # {tag}", f"{fork_commit} # {comment}"))
                result = self.run_check()
                self.assert_rejected(result, expected)
                self.assertNotIn("someone", "".join(call["argv"][1] for call in self.calls()))

    def test_rejects_pins_without_a_full_release_comment(self) -> None:
        commit, tag = self.checkout()
        original = self.read("release.yml")
        pin = f"uses: actions/checkout@{commit} # {tag}\n"
        upstream = dict(self.remotes)
        for case, replacement in (
            ("missing comment", f"uses: actions/checkout@{commit}\n"),
            ("floating major tag", f"uses: actions/checkout@{commit} # v7\n"),
            ("floating minor tag", f"uses: actions/checkout@{commit} # v7.0\n"),
            ("tag without v", f"uses: actions/checkout@{commit} # {tag[1:]}\n"),
            ("text after the tag", f"uses: actions/checkout@{commit} # {tag} reviewed\n"),
            ("branch", "uses: actions/checkout@main\n"),
            ("dot segment repository", f"uses: actions/..@{commit} # {tag}\n"),
            ("quoted key", f'"uses": actions/checkout@{commit} # {tag}\n'),
        ):
            for arguments in ((), ("--allow-offline",)):
                with self.subTest(case=case, arguments=arguments):
                    self.write("release.yml", original.replace(pin, replacement, 1))
                    # The comment rule needs no network, so it fails even offline.
                    self.remotes = {url: "unreachable" for url in upstream} if arguments else upstream
                    result = self.run_check(*arguments)
                    self.assert_rejected(result, "release.yml:")
                    self.assertIn("upstream release as '# vX.Y.Z'", result.stderr)

    def test_annotated_tags_resolve_to_their_peeled_commit(self) -> None:
        commit, tag = self.checkout()
        tag_object = "a" * 40
        self.remotes["https://github.com/actions/checkout"] = [[tag_object, f"refs/tags/{tag}"],
                                                               [commit, f"refs/tags/{tag}^{{}}"]]
        result = self.run_check()
        self.assertEqual(result.returncode, 0, result.stderr)
        # Pinning the tag object instead of its commit is not the tagged commit.
        self.write("release.yml", self.read("release.yml").replace(commit, tag_object))
        self.assert_rejected(self.run_check(), f"actions/checkout@{tag_object} is not {tag}, which upstream resolves to {commit}")

    def test_only_the_exact_tag_ref_counts(self) -> None:
        commit, tag = self.checkout()
        branch = [["b" * 40, f"refs/heads/refs/tags/{tag}"], ["b" * 40, f"refs/heads/refs/tags/{tag}^{{}}"]]
        self.remotes["https://github.com/actions/checkout"] = branch + [[commit, f"refs/tags/{tag}"]]
        result = self.run_check()
        self.assertEqual(result.returncode, 0, result.stderr)
        self.remotes["https://github.com/actions/checkout"] = branch
        self.assert_rejected(self.run_check(), f"actions/checkout has no tag {tag} upstream")

    def test_action_subdirectories_resolve_their_repository(self) -> None:
        commit, tag = self.checkout()
        self.write("release.yml", self.read("release.yml").replace(
            f"actions/checkout@{commit}", f"actions/checkout/nested/path@{commit}"))
        result = self.run_check()
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("https://github.com/actions/checkout", [call["argv"][1] for call in self.calls()])

    def test_unreachable_github_fails_closed_unless_offline_is_allowed(self) -> None:
        upstream = dict(self.remotes)
        self.remotes = {url: "unreachable" for url in upstream}
        self.assert_rejected(self.run_check(), "cannot verify actions/checkout")
        result = self.run_check("--allow-offline")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("skipped the upstream action tag check, GitHub is unreachable", result.stderr)
        self.assertEqual(len(self.calls()), 1)
        # Losing the network part way through skips the remaining lookups.
        lost = "https://github.com/actions/upload-artifact"
        self.remotes = dict(upstream, **{lost: "unreachable"})
        self.assert_rejected(self.run_check(), "cannot verify actions/upload-artifact")
        self.assertNotEqual([call["argv"][1] for call in self.calls()][-1], lost)
        result = self.run_check("--allow-offline")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("GitHub is unreachable", result.stderr)
        looked_up = [call["argv"][1] for call in self.calls()]
        self.assertGreater(len(looked_up), 1)
        self.assertEqual(looked_up[-1], lost)

    def test_other_git_failures_fail_even_when_offline_is_allowed(self) -> None:
        del self.remotes["https://github.com/actions/checkout"]
        for arguments in ((), ("--allow-offline",)):
            with self.subTest(arguments=arguments):
                self.assert_rejected(self.run_check(*arguments), "cannot verify actions/checkout")


if __name__ == "__main__":
    unittest.main()
