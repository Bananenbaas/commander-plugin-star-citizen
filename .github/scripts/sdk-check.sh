#!/usr/bin/env bash
set -euo pipefail
export LC_ALL=C

readonly sdk=https://github.com/cig-oss/starcitizen-sdk
readonly clone=$RUNNER_TEMP/sdk
readonly update=$RUNNER_TEMP/update
readonly new_schemas=$clone/crates/sc-telemetry-proto/proto
readonly release='^sc-[0-9]+\.[0-9]+\.[0-9]+$'
readonly commit_id='^[0-9a-f]{40}$'
readonly schema_name='^([A-Za-z0-9_]+/)*[A-Za-z0-9_]+\.proto$'

stop() {
  printf 'sdk-check: %s\n' "$1" >&2
  exit 1
}

note() {
  printf '%s\n' "$1" >&2
  if [[ -n ${GITHUB_STEP_SUMMARY:-} ]]; then
    printf '%s\n' "$1" >> "$GITHUB_STEP_SUMMARY"
  fi
}

commit_of() {
  awk -v ref="refs/tags/$2" '$2 == ref { own = $1 } $2 == ref "^{}" { peeled = $1 } END { print peeled ? peeled : own }' <<< "$1"
}

newest_of() {
  printf '%s\n' "$@" | sort -V | tail -n 1
}

pull_requests_from() {
  gh api --method GET "repos/$GITHUB_REPOSITORY/pulls" \
    -f state=all -f per_page=100 -f head="${GITHUB_REPOSITORY%%/*}:$1" \
    --jq '[.[] | select(.head.repo.full_name == .base.repo.full_name)] | length'
}

look() {
  local present refs names newest unusual='' name tag commit branches pulls work=update
  present=$(< proto/SDK_TAG)
  [[ $present =~ $release ]] || stop 'proto/SDK_TAG holds no release'
  refs=$(git ls-remote --tags --sort=-v:refname "$sdk" 'sc-*')
  names=$(cut -f 2 <<< "$refs" | sed -e 's|^refs/tags/||' -e 's|\^{}$||')
  newest=${names%%$'\n'*}
  [[ -n $newest ]] || stop 'the SDK has no sc-* tags'

  if [[ ${SIMULATE:-} == true ]]; then
    name=simulated
    tag=$present
  else
    if ! [[ $newest =~ $release ]]; then
      unusual=${refs%%$'\t'*}
      [[ $unusual =~ $commit_id ]] || stop 'the newest tag has no commit'
      note 'The newest sc-* tag of the SDK has an unusual name.'
    fi
    tag=$(grep -m 1 -E "$release" <<< "$names" || true)
    name=$tag
    if [[ -z $tag || $(newest_of "$present" "$tag") == "$present" ]]; then
      note "Nothing to do: $present is the newest release."
      report nothing "$present" "$present" '' "$unusual"
      return
    fi
  fi

  commit=$(commit_of "$refs" "$tag")
  [[ $commit =~ $commit_id ]] || stop "no commit for $tag"
  branches=$(git ls-remote --heads "https://github.com/$GITHUB_REPOSITORY" "refs/heads/sdk/$name")
  pulls=$(pull_requests_from "sdk/$name")
  [[ $pulls =~ ^[0-9]+$ ]] || stop 'the list of pull requests cannot be read'
  if [[ -n $branches ]]; then
    note "Nothing to do: the branch sdk/$name exists. To start again, delete it and run the watch by hand."
    work=nothing
  elif [[ $GITHUB_EVENT_NAME == schedule && $pulls != 0 ]]; then
    note "Nothing to do: there was a pull request from sdk/$name. To start again, run the watch by hand."
    work=nothing
  else
    note "Update to prepare: $name."
  fi
  report "$work" "$name" "$tag" "$commit" "$unusual"
}

report() {
  printf 'work=%s\nname=%s\ntag=%s\ncommit=%s\nunusual=%s\n' "$@"
}

fetch() {
  export GIT_LFS_SKIP_SMUDGE=1
  git init -q "$clone"
  git -C "$clone" fetch -q --depth 1 "$sdk" "refs/tags/$TAG"
  [[ $(git -C "$clone" rev-parse 'FETCH_HEAD^{commit}') == "$COMMIT" ]] || stop "$TAG moved while the watch ran"
  git -C "$clone" -c advice.detachedHead=false checkout -q "$COMMIT"
  if [[ ${SIMULATE:-} == true ]]; then
    simulate
  fi
}

simulate() {
  local types=$new_schemas/sc/game/telemetry/v1/types.proto
  sed -i -E 's/^( *)uint32 crime_stat = 8;/\1float simulated_field = 1000;/' "$types"
  grep -q 'float simulated_field = 1000;' "$types" || stop 'the simulation has no field to replace'
}

compare() {
  local code=0
  mkdir -p "$update"
  "$RUNNER_TEMP/sdkwatch" -old . -new "$clone" -used tools/sdk/sdkwatch/used.txt -out "$update/summary.txt" || code=$?
  [[ $code == 0 || $code == 3 ]] || stop "sdkwatch ended with $code"
  cat "$update/summary.txt"
  printf 'compare=%s\n' "$code" > "$update/outcomes.txt"
}

copy() {
  local path name
  [[ -d $new_schemas ]] || stop 'the SDK has no folder with schemas'
  find proto -type f -name '*.proto' -delete
  while IFS= read -r -d '' path; do
    name=${path#"$new_schemas/"}
    if [[ $name =~ $schema_name ]]; then
      install -D -m 644 -- "$path" "proto/$name"
    fi
  done < <(find "$new_schemas" -type f -print0)
  for name in LICENSE NOTICE; do
    if [[ -f $clone/$name && ! -L $clone/$name ]]; then
      install -m 644 -- "$clone/$name" "third_party/cig/$name"
    fi
  done
  printf '%s\n' "$TAG" > proto/SDK_TAG
}

collect() {
  find proto -type f -name '*.proto' -exec cp --parents -t "$update" -- {} +
  cp --parents -t "$update" -- proto/SDK_TAG internal/pb/*.pb.go third_party/cig/LICENSE third_party/cig/NOTICE
  printf 'generate=%s\nvet=%s\ntest=%s\ntools=%s\nbuild=%s\n' \
    "$GENERATE" "$VET" "$TEST" "$TOOLS" "$BUILD" >> "$update/outcomes.txt"
}

case ${1:-} in
  look | fetch | compare | copy | collect) "$1" ;;
  *) stop 'use: look, fetch, compare, copy or collect' ;;
esac
