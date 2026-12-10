# Blocksyncer policy index upgrade

New policy events replace the active statement set for their policy ID. The
blocksyncer marks previous statements as removed before inserting the new set,
within the same index transaction. An empty replacement still removes the old
statements.

Upgrading the binary does not repair policy IDs last indexed by an older binary.
An existing BSDB can therefore still contain obsolete grants. Rebuild the
permission index by replaying the ordered policy events with the fixed
blocksyncer into an isolated index, or use an equivalent reconciliation with
authoritative chain state. Validate active grants against the chain at a common
height before serving permission checks from the rebuilt index. Do not infer
the current policy from only the newest statement row: a policy can contain
multiple statements or no statements.
