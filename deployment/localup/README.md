# Local bootstrap identity

Run `--generate` before the first `--reset` to prepare the local configuration.
Each reset builds the SP binary, creates a fresh SP0 P2P identity, and
updates the other local nodes' bootstrap address. A normal stop/start reuses
the existing configuration. External peers of a reset QA network will need
its new public peer ID. This procedure is not a production key rotation.

Treat the generated `sp.info`, `db.info` and `config.toml` as private.
