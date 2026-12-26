#!/usr/bin/env bash
set -euo pipefail

repository=$(git rev-parse --show-toplevel)
cd "${repository}"

python3 tools/crate_prepare.py check-version --base "${CRATE_BASE_REVISION:-$(git rev-parse HEAD)}"
tools/generate.sh
buf breaking --against compatibility/baseline.binpb
generated=(proto gen crates/atrinik-protocol/src/generated ts/src/gen)
git diff --exit-code -- "${generated[@]}"
new_generated=$(git ls-files --others --exclude-standard -- "${generated[@]}")
if [[ -n ${new_generated} ]]; then
  printf 'Generated files are not committed:\n%s\n' "${new_generated}" >&2
  exit 1
fi

test -z "$(gofmt -l framing metaserver play validation tools/generate-access-fixtures tools/play-messages)"
go mod verify
go run ./tools/generate-access-fixtures --check
go vet ./...
go test ./...
go test -race ./...
# Use execution budgets to avoid the Go fuzz deadline race (https://go.dev/issue/75804).
go test -run '^$' -fuzz '^Fuzz' -fuzztime=120000x ./framing
go test -run '^$' -fuzz '^FuzzDecode$' -fuzztime=120000x ./play
go test -run '^$' -fuzz '^FuzzPublisher$' -fuzztime=120000x ./metaserver
go test -run '^$' -fuzz '^FuzzDirectoryJSON$' -fuzztime=120000x ./metaserver
go test -run '^$' -fuzz '^FuzzGamePublishJSON$' -fuzztime=120000x ./metaserver
go test -run '^$' -fuzz '^FuzzGamePublishJSON$' -fuzztime=120000x ./metaserver/v2
go test -run '^$' -fuzz '^FuzzClassicV3PublishJSON$' -fuzztime=120000x ./metaserver/v2
go test -run '^$' -fuzz '^FuzzDirectoryJSON$' -fuzztime=120000x ./metaserver/v2
go test -run '^$' -fuzz '^FuzzClassicV2PublishJSON$' -fuzztime=120000x ./metaserver

cmp LICENSE ts/LICENSE
npm run --prefix ts typecheck
npm test --prefix ts
tools/try-play-messages.sh

# Fetch every locked target dependency before the offline graph-policy checks.
cargo fetch --locked
cargo fmt --all --check
cargo clippy --workspace --all-targets -- -D warnings
cargo test --workspace --all-targets
cargo test --workspace --doc
cargo build --workspace --target x86_64-pc-windows-gnu
cmp LICENSE crates/atrinik-protocol/LICENSE

tools/check-dependencies.sh
tools/test-check-dependencies.sh
python3 tools/check-crate-release-policy.py
# The upstream action tag check needs the network. In GitHub Actions, Protocol
# validation runs it as its own fail-closed step on every PR and main push, so
# this script (also run by release.yml's package job) leaves it to that step.
# Locally it runs here and skips its lookups when GitHub cannot be reached.
if [[ ${GITHUB_ACTIONS:-} != true ]]; then
  python3 tools/check-action-tag-pins.py --allow-offline
fi
python3 -m unittest tools/test_crate_release_policy.py tools/test_action_tag_pins.py tools/test_access_route_schema.py tools/test_crate_archive.py tools/test_crate_release.py tools/test_rendezvous_admission.py
jq empty \
  fixtures/access-tokens-v1.json \
  fixtures/rendezvous-admission-v1.json \
  fixtures/access-routes-v1.json \
  fixtures/access-route-bounds-v1.json \
  fixtures/access-route-state-v1.json \
  fixtures/access-resolve-v1.json \
  fixtures/metaserver-classic-publisher-v3.json \
  schema/access-route-v1.schema.json \
  schema/access-resolve-v1.schema.json \
  fixtures/metaserver-directory-v2.json \
  fixtures/metaserver-directory-v2/*.json \
  fixtures/metaserver-game-publisher-v2.json \
  schema/metaserver-directory-v2.schema.json \
  schema/metaserver-game-publisher-v2.schema.json \
  schema/metaserver-classic-publisher-v3.schema.json \
  fixtures/framing.json \
  fixtures/play-v1alpha1.json \
  fixtures/play-weather-v1.json \
  fixtures/metaserver-directory-v1.json \
  fixtures/metaserver-directory-v1/*.json \
  fixtures/metaserver-game-publisher-v1.json \
  fixtures/metaserver-classic-publisher-v2.json \
  fixtures/metaserver-publisher-v1.json \
  schema/metaserver-classic-publisher-v2.schema.json \
  schema/metaserver-game-publisher-v1.schema.json \
  schema/metaserver-directory-v1.schema.json \
  provenance/reuse.json \
  policy/dependencies.json \
  policy/rust-crate-release.json \
  policy/rust-crate-publishing.json
test -s fixtures/metaserver-directory-v1/projection.xml

release_output=
protocol_crate_listing=
protocol_crate_extract=
protocol_crate_target=
wrong_revision_release_output=
play_consumer=
cleanup_release_validation() {
  if [[ -n ${protocol_crate_listing} ]]; then
    rm -f -- "${protocol_crate_listing}"
  fi
  if [[ -n ${protocol_crate_extract} ]]; then
    rm -rf -- "${protocol_crate_extract}"
  fi
  if [[ -n ${protocol_crate_target} ]]; then
    rm -rf -- "${protocol_crate_target}"
  fi
  if [[ -n ${wrong_revision_release_output} ]]; then
    rm -rf -- "${wrong_revision_release_output}"
  fi
  if [[ -n ${play_consumer} ]]; then
    rm -rf -- "${play_consumer}"
  fi
  if [[ -n ${release_output} ]]; then
    rm -rf -- "${release_output}"
  fi
}
trap cleanup_release_validation EXIT

release_output=$(mktemp -d /tmp/atrinik-protocol-release.XXXXXX)
rmdir "${release_output}"
tools/package-release.sh "${release_output}" 999.0.0-validation
test -s "${release_output}/SHA256SUMS"
python3 tools/test_release_checksums.py "${release_output}"
(
  cd "${release_output}"
  sha256sum --check SHA256SUMS
)
# The released npm package works on its own, with the locked Protobuf-ES that was
# already checked. Nothing is fetched here.
play_consumer=$(mktemp -d /tmp/atrinik-play-consumer.XXXXXX)
printf '{"private":true,"type":"module"}\n' >"${play_consumer}/package.json"
install -d "${play_consumer}/node_modules/@atrinik/play-protocol" \
  "${play_consumer}/node_modules/@bufbuild"
tar -xzf "${release_output}/atrinik-play-protocol-999.0.0-validation.tgz" \
  --strip-components=1 -C "${play_consumer}/node_modules/@atrinik/play-protocol"
jq -e '.dependencies | keys == ["@bufbuild/protobuf"]' \
  "${play_consumer}/node_modules/@atrinik/play-protocol/package.json" >/dev/null
cp -R ts/node_modules/@bufbuild/protobuf "${play_consumer}/node_modules/@bufbuild/"
cat >"${play_consumer}/use.js" <<'JAVASCRIPT'
import { decodeServer, encodeClient } from "@atrinik/play-protocol";
const alive = encodeClient({ message: { case: "alive", value: { number: 7 } } });
const check = decodeServer(Uint8Array.of(0x22, 2, 8, 7));
if (Buffer.from(alive).toString("hex") !== "2a020807" || check.message.value.number !== 7) {
  throw new Error("the released package does not work");
}
JAVASCRIPT
node "${play_consumer}/use.js"
protocol_crate_version=$(cargo metadata --locked --offline --no-deps \
  --format-version 1 \
  | jq -er '.packages[] | select(.name == "atrinik-protocol") | .version')
protocol_crate_asset="atrinik-protocol-${protocol_crate_version}.crate"
test "$(jq -er '.schema_version' "${release_output}/provenance.json")" = 2
jq -e --slurpfile policy policy/rust-crate-release.json '
  .rust_crate == {
    name: $policy[0].name,
    version: $policy[0].version,
    asset: $policy[0].asset,
    repository_release: $policy[0].repository_release,
    revision: $policy[0].revision,
    sha256: $policy[0].sha256,
    included: false
  }
' "${release_output}/provenance.json" >/dev/null
test -s "${release_output}/${protocol_crate_asset}"
python3 - "${release_output}/crate-release.json" <<'PYTHON'
import json
import sys
value = json.load(open(sys.argv[1]))
assert value["source_tag"] == "v0.0.0"
assert value["crates"][0]["name"] == "atrinik-protocol"
PYTHON

# Published artifact policy remains immutable; the Cargo manifest alone names
# the source crate version, which the policy check requires to advance past it.
python3 tools/check-crate-release-policy.py
protocol_crate_release=$(jq -er '.repository_release' \
  policy/rust-crate-release.json)
protocol_crate_revision=$(jq -er '.revision' policy/rust-crate-release.json)
test "$(git rev-list -n 1 "v${protocol_crate_release}")" \
  = "${protocol_crate_revision}"

if [[ $(git rev-parse HEAD) != "${protocol_crate_revision}" ]]; then
  wrong_revision_release_output=$(mktemp -d \
    /tmp/atrinik-protocol-wrong-revision-release.XXXXXX)
  rmdir "${wrong_revision_release_output}"
  if tools/package-release.sh "${wrong_revision_release_output}" \
    "${protocol_crate_release}" >/dev/null 2>&1; then
    echo "Non-owning revision emitted the policy-owned Rust crate." >&2
    exit 1
  fi
  test ! -e "${wrong_revision_release_output}/${protocol_crate_asset}"
fi

protocol_crate_target=$(mktemp -d /tmp/atrinik-protocol-crate.XXXXXX)
cargo package --locked --offline --allow-dirty \
  --manifest-path crates/atrinik-protocol/Cargo.toml \
  --target-dir "${protocol_crate_target}"
test -s "${protocol_crate_target}/package/${protocol_crate_asset}"
python3 - "${protocol_crate_target}/package/${protocol_crate_asset}" "$(git rev-parse HEAD)" "${protocol_crate_version}" <<'PYTHON'
from pathlib import Path
import sys
from tools.crate_archive import verify_crate
verify_crate(Path(sys.argv[1]), sys.argv[2], Path("policy/rust-crate-files.txt").read_text().splitlines(), sys.argv[3])
PYTHON
protocol_crate_listing=$(mktemp /tmp/atrinik-protocol-crate-files.XXXXXX)
protocol_crate_extract=$(mktemp -d /tmp/atrinik-protocol-crate-extract.XXXXXX)
tar -tzf "${protocol_crate_target}/package/${protocol_crate_asset}" \
  | sed "s#^atrinik-protocol-${protocol_crate_version}/##" \
  | LC_ALL=C sort >"${protocol_crate_listing}"
diff -u policy/rust-crate-files.txt "${protocol_crate_listing}"
tar -xzf "${protocol_crate_target}/package/${protocol_crate_asset}" \
  -C "${protocol_crate_extract}"
if ! cargo metadata --locked --offline --no-deps --format-version 1 \
  --manifest-path \
  "${protocol_crate_extract}/atrinik-protocol-${protocol_crate_version}/Cargo.toml" \
  | jq -e --arg name atrinik-protocol '
      (.packages | map(select(.name == $name))) as $packages
      | (($packages | length) == 1)
        and (all($packages[0].dependencies[];
          ((.source // "") | startswith("registry+"))))
    ' >/dev/null; then
  echo "Packaged Rust protocol contains a path or Git dependency." >&2
  exit 1
fi

git diff --check
