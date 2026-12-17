#!/bin/sh
set -u

name=riskelle-risk-check

fail() {
	echo "$name: $*"
	exit 2
}

[ $# -eq 1 ] || fail "usage: riskelle-risk-check.sh BASE"
base=$1

command -v riskelle >/dev/null 2>&1 || fail "riskelle is not on the PATH"
command -v jq >/dev/null 2>&1 || fail "jq is not on the PATH"
command -v git >/dev/null 2>&1 || fail "git is not on the PATH"
git rev-parse --git-dir >/dev/null 2>&1 || fail "not in a Git checkout"
git rev-parse -q --verify "$base^{commit}" >/dev/null 2>&1 || fail "base ref $base does not exist"

report=$(riskelle score --base "$base" --head HEAD) || fail "riskelle score --base $base --head HEAD failed"
total=$(printf '%s\n' "$report" | jq -r '.total') || fail "riskelle's report has no total"
level=$(printf '%s\n' "$report" | jq -r '.level') || fail "riskelle's report has no level"
case $total in '' | *[!0-9]*) fail "riskelle's report has no total" ;; esac

case $level in
Low | Medium)
	echo "riskelle: total $total, level $level"
	exit 0
	;;
High)
	triggers=$(printf '%s\n' "$report" | jq -r '[.triggers[] | .class + " (" + .why + ": " + (.paths | join(", ")) + ")"] | join("; ")') ||
		fail "riskelle's report has no triggers"
	[ -n "$triggers" ] || triggers=none
	echo "SATELLE-FINDING riskelle-high total $total, level High, triggers: $triggers"
	exit 1
	;;
*)
	fail "riskelle's report has no level Low, Medium or High: $level"
	;;
esac
