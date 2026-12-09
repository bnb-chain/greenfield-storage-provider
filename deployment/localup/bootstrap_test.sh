#!/usr/bin/env bash
# No external services or real keys. All reset operations are test doubles.
set -eu
source "$(dirname "${BASH_SOURCE[0]}")/localup.sh"
expected_key=$(printf '%064d' 1)
expected_id=16Uiu$(printf 'a%.0s' {1..48})
calls=
stop_sp() { calls+=s; }
reset_sql_db() { calls+=d; }
reset_piece_store() { calls+=p; }
build_sp() { calls+=b; }
install_sp_binaries() { calls+=i; }
make_config() {
  [[ $SP0_P2P_PRIVATE_KEY == "$expected_key" && $SP0_P2P_NODE_ID == "$expected_id" ]] || return 1
  calls+=c
}
invalid_pair() { echo "invalid output"; }
valid_pair() {
  [[ "$*" == "p2p.create.key -n 1" ]] || return 1
  printf '0 private key: %s\n0 node id key: %s\n' "$expected_key" "$expected_id"
}
sp_bin=invalid_pair
if reset_sp 2>/dev/null; then exit 1; fi
[[ $calls == b ]]
calls=
sp_bin=valid_pair
reset_sp
[[ $calls == bsdpic ]]

calls=
build_sp() { return 1; }
if reset_sp; then exit 1; fi
[[ -z $calls ]]
