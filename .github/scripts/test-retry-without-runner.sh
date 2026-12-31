#!/usr/bin/env bash
# Tests for retry-without-runner.sh, with a stand-in `gh` that plays back one line for each attempt of a run.
# Run: bash .github/scripts/test-retry-without-runner.sh
set -uo pipefail

script="$(cd "$(dirname "$0")" && pwd)/retry-without-runner.sh"
failures=0
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

# The stand-in keeps the attempt it is at in a file. A line of $tmp/attempts is the run's conclusion, then
# its jobs' conclusions with the runner each had (0 for none). A third part, `late`, is for a job that GitHub
# made only when the others had ended, as the one that sums them up.
mkdir "$tmp/bin"
cat >"$tmp/bin/gh" <<'GH'
#!/usr/bin/env bash
attempt="$(cat "$FAKE/attempt")"
read -r conclusion jobs <<<"$(sed -n "${attempt}p" "$FAKE/attempts")"
# After every retry, GitHub's API fails once and then shows the run in progress once.
if [[ -e "$FAKE/api-down" ]]; then
  mv "$FAKE/api-down" "$FAKE/running"
  echo "HTTP 502" >&2
  exit 1
elif [[ -e "$FAKE/running" ]]; then
  rm "$FAKE/running"
  echo "{\"id\":7,\"status\":\"in_progress\",\"conclusion\":null,\"run_attempt\":$attempt}"
  exit 0
fi
case "$*" in
  *"-X POST"*"/actions/runs/7/rerun-failed-jobs"*)
    echo $((attempt + 1)) >"$FAKE/attempt"
    touch "$FAKE/api-down"
    ;;
  *"/actions/runs/7/jobs"*)
    list=""
    for job in $jobs; do
      IFS=: read -r result runner late <<<"$job"
      created=2026-01-01T10:00:00Z ended=2026-01-01T10:15:00Z
      [[ -z "$late" ]] || created="$ended"
      list="$list${list:+,}{\"name\":\"job\",\"conclusion\":\"$result\",\"runner_id\":$runner"
      list="$list,\"created_at\":\"$created\",\"completed_at\":\"$ended\"}"
    done
    echo "{\"jobs\":[$list]}"
    ;;
  *"/actions/runs/7"*)
    echo "{\"id\":7,\"workflow_id\":3,\"event\":\"push\",\"head_branch\":\"main\",\"status\":\"completed\",\"conclusion\":\"$conclusion\",\"run_attempt\":$attempt}"
    ;;
  *"/actions/workflows/3/runs"*)
    echo "{\"workflow_runs\":[{\"id\":$(cat "$FAKE/newest")}]}"
    ;;
  *)
    echo "unexpected: gh $*" >&2
    exit 1
    ;;
esac
GH
chmod +x "$tmp/bin/gh"

# expect <name> <wanted exit status> <wanted number of retries> <newest run of the branch> <attempts...>
expect() {
  local name="$1" wanted_status="$2" wanted_retries="$3" newest="$4"
  shift 4
  rm -f "$tmp/api-down" "$tmp/running"
  echo 1 >"$tmp/attempt"
  echo "$newest" >"$tmp/newest"
  printf '%s\n' "$@" >"$tmp/attempts"
  local out status=0
  out="$(PATH="$tmp/bin:$PATH" FAKE="$tmp" GITHUB_REPOSITORY=o/r POLL_SECONDS=0 bash "$script" 7 2>&1)" || status=$?
  local retries=$(($(cat "$tmp/attempt") - 1))
  if [[ "$status" != "$wanted_status" || "$retries" != "$wanted_retries" ]]; then
    echo "FAIL: $name: wanted exit $wanted_status after $wanted_retries retries, got $status after $retries: $out"
    failures=$((failures + 1))
  fi
}

none="failure success:5 cancelled:0"
expect "a job that got no runner is retried" 0 1 7 "$none" "success success:5 success:6"
expect "it is retried until it gets one" 0 3 7 "$none" "$none" "$none" "success success:5 success:6"
expect "it gives up after three retries" 1 3 7 "$none" "$none" "$none" "$none"
expect "a check that failed is not retried" 0 0 7 "failure success:5 failure:6"
expect "nor next to a job that got no runner" 0 0 7 "failure failure:5 cancelled:0"
expect "a check that fails in a retry ends the retries" 0 1 7 "$none" "failure success:5 failure:6"
summed="failure success:5 cancelled:0 failure:6:late"
expect "a last job that failed because of it does not stop the retry" 0 1 7 "$summed" "success success:5 success:6 success:7:late"
expect "that last job does not hide a check that failed" 0 0 7 "failure failure:5 cancelled:0 failure:6:late"
expect "a job stopped on its runner is not retried" 0 0 7 "failure success:5 cancelled:6"
expect "a run stopped by hand is not retried" 0 0 7 "cancelled success:5 cancelled:0"
expect "nor is one that a newer run replaced" 0 0 8 "$none"

((failures == 0)) && echo "retry-without-runner: all passed"
exit $((failures > 0))
