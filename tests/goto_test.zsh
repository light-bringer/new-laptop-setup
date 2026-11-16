#!/usr/bin/env zsh
# Extracts the goto() function from tasks/goto.yml and checks the clone URL
# and target directory it derives for each supported input form.
set -u

repo_root="${0:A:h:h}"
func_src=$(awk '
  /^          goto\(\) \{$/ { inside = 1 }
  inside { sub(/^          /, ""); print }
  inside && /^}$/ { exit }
' "$repo_root/tasks/goto.yml")

[[ -n "$func_src" ]] || { echo "FAIL: could not extract goto() from tasks/goto.yml"; exit 1; }
eval "$func_src"

export GOTO_ROOT="$(mktemp -d)"
export GOTO_DEFAULT_USER="defaultorg"
export GOTO_PLATFORM="gitlab"
export GOTO_DOMAIN="gitlab.com"

git() { CLONED_URL="$2"; CLONED_DIR="$3"; mkdir -p "$3"; }

failures=0
check() {
  local input=$1 want_url=$2 want_dir=$3
  CLONED_URL="" CLONED_DIR=""
  goto "$input" >/dev/null
  if [[ "$CLONED_URL" == "$want_url" && "$CLONED_DIR" == "$GOTO_ROOT/$want_dir" ]]; then
    echo "ok   $input"
  else
    echo "FAIL $input -> url=$CLONED_URL dir=$CLONED_DIR (want $want_url, $GOTO_ROOT/$want_dir)"
    failures=$((failures + 1))
  fi
  cd /
}

check repo                                     git@gitlab.com:defaultorg/repo.git         gitlab.com/defaultorg/repo
check org/repo                                 git@gitlab.com:org/repo.git                gitlab.com/org/repo
check github.com/light-bringer/zerodha-algo-trader git@github.com:light-bringer/zerodha-algo-trader.git github.com/light-bringer/zerodha-algo-trader
check gitlab.com/group/sub/proj                git@gitlab.com:group/sub/proj.git          gitlab.com/group/sub/proj
check https://github.com/u/r.git               git@github.com:u/r.git                     github.com/u/r
check git@github.com:u/r2.git                  git@github.com:u/r2.git                    github.com/u/r2

rm -rf "$GOTO_ROOT"
(( failures == 0 )) || { echo "$failures failure(s)"; exit 1; }
echo "all goto tests passed"
