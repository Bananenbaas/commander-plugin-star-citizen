#!/usr/bin/env bash
set -euo pipefail
export LC_ALL=C

readonly update=$RUNNER_TEMP/update
readonly texts=$RUNNER_TEMP/texts
readonly sdk_page=https://github.com/cig-oss/starcitizen-sdk
readonly repo_page=${GITHUB_SERVER_URL:-https://github.com}/$GITHUB_REPOSITORY
readonly log_page=$repo_page/actions/runs/$GITHUB_RUN_ID
readonly watch_page=$repo_page/actions/workflows/sdk-watch.yml
readonly bot_name='github-actions[bot]'
readonly bot_address='41898282+github-actions[bot]@users.noreply.github.com'

readonly release='^sc-[0-9]+\.[0-9]+\.[0-9]+$'
readonly commit_id='^[0-9a-f]{40}$'
readonly accepted='^(proto/([A-Za-z0-9_]+/)*[A-Za-z0-9_]+\.proto|proto/SDK_TAG|internal/pb/[a-z0-9_]+\.pb\.go|third_party/cig/(LICENSE|NOTICE)|summary\.txt|outcomes\.txt)$'
readonly not_in_summary='[^A-Za-z0-9_./ ,:;()+!-]'
readonly most_files=500
readonly most_kilobytes=4096
readonly most_kilobytes_together=16384
readonly most_summary_bytes=50000

readonly steps=(generate vet test tools build)
declare -rA step_names=(
  [generate]='Generate the Go code'
  [vet]='Vet the plugin'
  [test]='Test the plugin'
  [tools]='Test the tools'
  [build]='Build for Windows'
)

stop() {
  printf 'sdk-publish: %s\n' "$1" >&2
  exit 1
}

check_names() {
  [[ $NAME == simulated || $NAME == "$TAG" ]] || stop 'the update has an unexpected name'
  [[ $TAG =~ $release ]] || stop 'the tag has an unexpected form'
  [[ $COMMIT =~ $commit_id ]] || stop 'the commit has an unexpected form'
}

accept() {
  local path name count=0
  while IFS= read -r -d '' path; do
    name=${path#"$update/"}
    [[ -f $path && ! -L $path && $name =~ $accepted ]] || stop "unexpected in the update: $(printf '%q' "$name")"
    count=$((count + 1))
  done < <(find "$update" ! -type d -print0)
  ((count <= most_files)) || stop 'the update holds too many files'
  [[ -z $(find "$update" -type f -size "+${most_kilobytes}k") ]] || stop 'the update holds a file that is too big'
  [[ $(du -sk -- "$update" | cut -f 1) -le $most_kilobytes_together ]] || stop 'the update is too big'
  [[ $(< "$update/proto/SDK_TAG") == "$TAG" ]] || stop 'proto/SDK_TAG holds another tag'
  [[ -n $(find "$update/proto" -name '*.proto') ]] || stop 'the update holds no schemas'
  [[ -n $(find "$update/internal/pb" -name '*.pb.go') ]] || stop 'the update holds no generated code'
  accept_summary
  accept_outcomes
}

accept_summary() {
  local file=$update/summary.txt
  [[ -s $file && $(wc -c < "$file") -le $most_summary_bytes ]] || stop 'the summary is empty or too long'
  if grep -qa "$not_in_summary" "$file" || [[ $(tr -d '\0\r' < "$file" | wc -c) -ne $(wc -c < "$file") ]]; then
    stop 'the summary holds unexpected characters'
  fi
}

accept_outcomes() {
  local file=$update/outcomes.txt step
  [[ $(wc -l < "$file") -eq $((${#steps[@]} + 1)) ]] || stop 'the outcomes are not complete'
  grep -qxE 'compare=(0|3)' "$file" || stop 'the outcome of the comparison is missing'
  for step in "${steps[@]}"; do
    grep -qxE "$step=(success|failure|cancelled|skipped)" "$file" || stop "the outcome of $step is missing"
  done
}

apply() {
  local path name
  find proto -type f -name '*.proto' -delete
  find internal/pb -maxdepth 1 -type f -name '*.pb.go' -delete
  while IFS= read -r -d '' path; do
    name=${path#"$update/"}
    if [[ $name == */* ]]; then
      install -D -m 644 -- "$path" "$name"
    fi
  done < <(find "$update" -type f -print0)
  sed -i -E \
    -e "s/^- Tag: \`sc-[0-9.]+\`\$/- Tag: \`$TAG\`/" \
    -e "s/^- Commit: \`[0-9a-f]{40}\`\$/- Commit: \`$COMMIT\`/" \
    third_party/cig/README.md
}

commit() {
  local message="Update the files from CIG's SDK to $TAG"
  if [[ $NAME == simulated ]]; then
    message="Test the SDK watch with a simulated change"
  fi
  git switch -q -c "sdk/$NAME"
  git add -A -- proto internal/pb third_party/cig
  git -c user.name="$bot_name" -c user.email="$bot_address" commit -q -m "$message"
}

outcome_of() {
  sed -n "s/^$1=//p" "$update/outcomes.txt"
}

failed_steps() {
  local step
  for step in "${steps[@]}"; do
    if [[ $(outcome_of "$step") != success ]]; then
      printf 'the step "%s" did not pass\n' "${step_names[$step]}"
    fi
  done
}

reasons() {
  sed -n -E 's/^Needs a look: ([A-Za-z ]{1,80})$/\1/p' "$update/summary.txt"
  failed_steps
}

subject() {
  if [[ $NAME == simulated ]]; then
    printf '[Test] '
  fi
  printf "CIG's SDK %s" "$NAME"
}

changes() {
  printf '```diff\n%s\n```\n' "$(< "$update/summary.txt")"
}

results() {
  local step result
  printf '| Step | Result |\n|---|---|\n'
  for step in "${steps[@]}"; do
    case $(outcome_of "$step") in
      success) result=passed ;;
      failure) result=failed ;;
      *) result='did not run' ;;
    esac
    printf '| %s | %s |\n' "${step_names[$step]}" "$result"
  done
}

origin() {
  if [[ $NAME == simulated ]]; then
    printf "This is a test of the SDK watch. The change is made up, CIG didn't publish it.\n"
  else
    printf 'CIG published [%s](%s/releases/tag/%s) of its Star Citizen SDK.\n' "$TAG" "$sdk_page" "$TAG"
  fi
}

write_pull_request() {
  local what='telemetry schema changed'
  if grep -qxF 'No changes in the telemetry schema.' "$update/summary.txt"; then
    what='no changes in the telemetry schema'
  fi
  mkdir -p "$texts"
  printf '%s: %s\n' "$(subject)" "$what" > "$texts/pull-title"
  {
    printf 'Click "Approve workflows to run": the Windows tests have not run yet.\n\n'
    origin
    printf '\n## What changed\n\n'
    changes
    printf '\n## Results on Linux\n\n'
    results
    printf '\n[Log of the run](%s)\n\n## What to do\n\n' "$log_page"
    if [[ $NAME == simulated ]]; then
      printf "Don't merge this. Close it and delete the branch \`sdk/%s\`.\n" "$NAME"
    elif [[ -n $(reasons) ]]; then
      printf 'This needs work first. Adapt the code on the branch `sdk/%s`, then merge.\n' "$NAME"
    else
      printf 'If the changes look right and the Windows tests pass, merge this.\n'
    fi
    if [[ $NAME != simulated ]]; then
      printf 'To skip this release, close this pull request. The watch then leaves %s alone.\n' "$TAG"
    fi
  } > "$texts/pull-body.md"
}

prepare() {
  check_names
  accept
  apply
  commit
  write_pull_request
}

write_issue() {
  local folder=$texts/issues/$1
  mkdir -p "$folder"
  printf '%s\n' "$2" > "$folder/seen-in"
  printf '%s\n' "$3" > "$folder/title"
  cat > "$folder/body.md"
}

issue_unusual_tag() {
  [[ $UNUSUAL =~ $commit_id ]] || stop 'the unusual tag has an unexpected commit'
  write_issue unusual-tag all "CIG's SDK has a new tag with an unusual name (${UNUSUAL:0:7})" << BODY
The newest \`sc-*\` tag of CIG's SDK doesn't look like \`sc-5.0.4\`, so the watch can't use it. It may be a preview, or CIG changed how it names releases.

**What to do:** look at [CIG's tags]($sdk_page/tags) for the tag at commit \`${UNUSUAL:0:7}\`. If it's a preview, close this issue. If CIG names its releases in a new way, the watch needs a change in \`.github/scripts/sdk-check.sh\`.
BODY
}

issue_check_failed() {
  write_issue check-failed open 'The SDK watch could not check for a new release' << BODY
The watch stopped before it could compare CIG's SDK with the files here. A new release may be waiting.

**What to do:** open [the log of the run]($log_page) to see which step stopped, then click **Re-run all jobs**. A network fault passes by itself. If CIG moved its files, the watch needs a change.

Close this issue when a run passes.
BODY
}

issue_not_published() {
  write_issue not-published open "$(subject) needs a look: $1" << BODY
$(origin)

$2 Nothing was changed on \`$GITHUB_REF_NAME\`.

**What to do:** open [the log of the run]($log_page) to see why. Then [run the watch again]($watch_page) with **Run workflow**. If the branch \`sdk/$NAME\` exists, delete it first.
BODY
}

issue_needs_look() {
  local list=$1 link action compare_page=$repo_page/compare/$GITHUB_REF_NAME...sdk/$NAME?expand=1
  if [[ $PULL == success ]]; then
    link=$(< "$texts/pull-page")
    [[ $link =~ ^https://[a-z0-9.-]+/$GITHUB_REPOSITORY/pull/[0-9]+$ ]] || link=$compare_page
    action="[open the pull request]($link)"
  else
    action="[make the pull request by hand]($compare_page)"
  fi
  if [[ $NAME == simulated ]]; then
    action+=", close it, delete the branch \`sdk/$NAME\` and close this issue."
  else
    action+=", adapt the code on the branch \`sdk/$NAME\` where needed, and merge it. Then close this issue."
  fi
  write_issue needs-look open "$(subject) needs a look: ${list%%$'\n'*}" << BODY
$(origin)

Needs a look:

$(sed 's/^/- /' <<< "$list")

**What to do:** $action [The log of the run]($log_page) has the details.

$(changes)
BODY
}

issues() {
  local list
  mkdir -p "$texts/issues"
  if [[ -n $UNUSUAL ]]; then
    issue_unusual_tag
  fi
  if [[ $CHECK != success ]]; then
    issue_check_failed
    return
  fi
  if [[ $WORK != update ]]; then
    return
  fi
  check_names
  if [[ $PREPARE != success ]]; then
    issue_not_published 'the update could not be prepared' \
      'The files from the check could not be loaded, or something in them was not expected.'
    return
  fi
  if [[ $PUSH != success ]]; then
    issue_not_published 'the branch could not be pushed' 'The update is ready, but GitHub did not take the branch.'
    return
  fi
  list=$(reasons)
  if [[ -z $list && $(outcome_of compare) != 0 ]]; then
    list='the changes need manual work'
  fi
  if [[ $PULL != success ]]; then
    list+=${list:+$'\n'}'the pull request could not be made'
  fi
  if [[ -n $list ]]; then
    issue_needs_look "$list"
  fi
}

open_issues() {
  local folder title seen
  for folder in "$texts"/issues/*/; do
    [[ -d $folder ]] || continue
    title=$(< "${folder}title")
    seen=$(gh api --method GET --paginate "repos/$GITHUB_REPOSITORY/issues" \
      -f state="$(< "${folder}seen-in")" -f creator="$bot_name" -f per_page=100 \
      --jq '.[] | select(.pull_request == null and .user.login == "github-actions[bot]") | .title')
    if grep -qxF -- "$title" <<< "$seen"; then
      printf 'There is already an issue: %s\n' "$title"
    else
      gh issue create --repo "$GITHUB_REPOSITORY" --title "$title" --body-file "${folder}body.md"
    fi
  done
}

case ${1:-} in
  prepare | issues) "$1" ;;
  open-issues) open_issues ;;
  *) stop 'use: prepare, issues or open-issues' ;;
esac
