#!/usr/bin/env bash
set -euo pipefail

# Only crate preparation reads the release catalog with the read-only job token,
# and it strips the token again before Cargo runs. No other command below may
# inherit it (this limits accidental exposure; it is not a barrier against
# hostile code running as this user). declare +x also drops a plain inherited
# export of the holder's own name, so never export the holder.
declare +x catalog_read_token=${GH_READ_TOKEN-}
unset GH_READ_TOKEN

repository=$(git rev-parse --show-toplevel)
cd "${repository}"

output=${1:-dist}
version=${2:-$(git describe --tags --always --dirty)}
if [[ ! ${version} =~ ^[0-9A-Za-z][0-9A-Za-z.+-]*$ ]]; then
  echo "Invalid release version: ${version}" >&2
  exit 2
fi
if [[ -e ${output} ]]; then
  echo "Release output already exists: ${output}" >&2
  exit 1
fi
install -d "${output}"

crate_policy=policy/rust-crate-release.json
jq -e '
  .schema_version == 1
    and (.name | type == "string" and length > 0)
    and (.version | test("^[0-9]+\\.[0-9]+\\.[0-9]+$"))
    and (.repository_release | test("^[0-9]+\\.[0-9]+\\.[0-9]+$"))
    and (.revision | test("^[0-9a-f]{40}$"))
    and (.asset | test("^[A-Za-z0-9_.-]+\\.crate$"))
    and (.sha256 | test("^[0-9a-f]{64}$"))
' "${crate_policy}" >/dev/null
crate_name=$(jq -er '.name' "${crate_policy}")
crate_version=$(jq -er '.version' "${crate_policy}")
crate_repository_release=$(jq -er '.repository_release' "${crate_policy}")
crate_revision=$(jq -er '.revision' "${crate_policy}")
crate_asset=$(jq -er '.asset' "${crate_policy}")
crate_sha256=$(jq -er '.sha256' "${crate_policy}")
test "${crate_asset}" = "${crate_name}-${crate_version}.crate"

# Source-release packaging never uploads or replaces the immutable registry
# artifact; registry publication is a separate automatic workflow operation.
python3 tools/check-crate-release-policy.py

crate_included=false
crate_target=
play_package=
cleanup_targets() {
  if [[ -n ${play_package} ]]; then
    rm -rf -- "${play_package}"
  fi
  if [[ -n ${crate_target} ]]; then
    rm -rf -- "${crate_target}"
  fi
}
trap cleanup_targets EXIT
if [[ ${version#v} == "${crate_repository_release}" ]]; then
  test "$(git rev-parse HEAD)" = "${crate_revision}"
  test "$(git rev-list -n 1 "v${crate_repository_release}")" \
    = "${crate_revision}"
  crate_target=$(mktemp -d /tmp/atrinik-protocol-crate.XXXXXX)
  cargo package --locked --offline --allow-dirty \
    --manifest-path crates/atrinik-protocol/Cargo.toml \
    --target-dir "${crate_target}"
  test "$(sha256sum "${crate_target}/package/${crate_asset}" \
    | cut -d ' ' -f 1)" = "${crate_sha256}"
  cp "${crate_target}/package/${crate_asset}" "${output}/${crate_asset}"
  crate_included=true
fi

archive="atrinik-protocol-${version}.tar.gz"
git archive --format=tar --prefix="atrinik-protocol-${version}/" HEAD \
  | gzip -n >"${output}/${archive}"
cp gen/descriptor/atrinik-game-v1.binpb "${output}/"
cp fixtures/framing.json fixtures/metaserver-directory-v1.json \
  fixtures/metaserver-game-publisher-v1.json \
  fixtures/metaserver-classic-publisher-v2.json \
  fixtures/metaserver-publisher-v1.json \
  schema/metaserver-directory-v1.schema.json \
  schema/metaserver-classic-publisher-v2.schema.json \
  schema/metaserver-game-publisher-v1.schema.json \
  spec/metaserver-directory.md spec/metaserver-publisher.md \
  THIRD_PARTY_NOTICES.md LICENSE "${output}/"
cp -R fixtures/metaserver-directory-v1 fixtures/metaserver-directory-v2 "${output}/"
cp fixtures/metaserver-directory-v2.json fixtures/metaserver-game-publisher-v2.json \
  fixtures/access-tokens-v1.json fixtures/rendezvous-admission-v1.json \
  fixtures/access-auth-v1.bin \
  fixtures/access-routes-v1.json fixtures/access-route-state-v1.json \
  fixtures/access-route-bounds-v1.json fixtures/access-client-hello-v1.tsv \
  fixtures/access-resolve-v1.json fixtures/metaserver-classic-publisher-v3.json \
  schema/access-route-v1.schema.json schema/access-resolve-v1.schema.json \
  schema/metaserver-directory-v2.schema.json \
  schema/metaserver-game-publisher-v2.schema.json \
  schema/metaserver-classic-publisher-v3.schema.json \
  spec/access-tokens.md spec/rendezvous-admission.md "${output}/"

python3 tools/contract_release_bundle.py "${output}" "${version}"
rm -rf -- "${output}/metaserver-directory-v1" \
  "${output}/metaserver-directory-v2"

# The TypeScript package for browsers. It goes to the GitHub release only.
play_package=$(mktemp -d /tmp/atrinik-play-package.XXXXXX)
npm ci --prefix ts --ignore-scripts --no-audit --no-fund --prefer-offline --loglevel=error
npm run --prefix ts build -- --outDir "${play_package}/dist"
cp ts/README.md ts/LICENSE "${play_package}/"
jq --arg version "${version#v}" \
  '.version = $version | del(.scripts, .devDependencies)' \
  ts/package.json >"${play_package}/package.json"
chmod -R u=rwX,go=rX "${play_package}"
npm pack "${play_package}" --pack-destination "${output}" --ignore-scripts --loglevel=error
test -s "${output}/atrinik-play-protocol-${version#v}.tgz"

SYFT_CHECK_FOR_APP_UPDATE=false syft dir:. \
  --exclude ./ts/node_modules \
  --source-name atrinik-protocol --source-version "${version}" \
  --output "cyclonedx-json=${output}/sbom.cdx.json"

jq -n \
  --arg version "${version}" \
  --arg crate_name "${crate_name}" \
  --arg crate_version "${crate_version}" \
  --arg crate_asset "${crate_asset}" \
  --arg crate_repository_release "${crate_repository_release}" \
  --arg crate_revision "${crate_revision}" \
  --arg crate_sha256 "${crate_sha256}" \
  --argjson crate_included "${crate_included}" \
  --arg revision "$(git rev-parse HEAD)" \
  --arg go "$(go version)" \
  --arg rust "$(rustc --version)" \
  --arg buf "$(buf --version)" \
  --arg protoc "$(protoc --version)" \
  '{
    schema_version: 2,
    version: $version,
    revision: $revision,
    rust_crate: {name: $crate_name, version: $crate_version,
      asset: $crate_asset, repository_release: $crate_repository_release,
      revision: $crate_revision, sha256: $crate_sha256,
      included: $crate_included},
    tools: {go: $go, rust: $rust, buf: $buf, protoc: $protoc}
  }' >"${output}/provenance.json"

prepare_options=()
if [[ ${version} == *-validation || ${CRATE_RELEASE_DRY_RUN:-0} == 1 ]]; then
  prepare_options+=(--dry-run)
fi
GH_READ_TOKEN=${catalog_read_token} python3 tools/crate_prepare.py prepare "${prepare_options[@]}" \
  --source-tag "v${version}" --output "$(realpath "${output}")"

(
  cd "${output}"
  # Semantic-release uploads build/release/*, so the downloadable output and
  # its checksum inventory must both be flat. SHA256SUMS cannot cover itself.
  test -z "$(find . -mindepth 1 -type d -print -quit)"
  mapfile -d '' -t checksum_files < <(
    find . -mindepth 1 -maxdepth 1 -type f ! -name SHA256SUMS -printf '%P\0' \
      | LC_ALL=C sort -z
  )
  sha256sum "${checksum_files[@]}" >SHA256SUMS
)
