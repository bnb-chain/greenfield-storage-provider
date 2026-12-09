## Pre-requisites for deployment
- MySql Database which is accessible from the k8s cluster where SP will be running in.
- storage_provider_db is created in MySql DB. (DB name is configurable in config.toml of gnfd-sp)
- block_syncer is created in Mysql DB. (can be in a different mysql to storage_provider_db one)
- S3 bucket created(equivalent object storage on other supported Cloud provider).
- AWS Secrets Manager store(equivalent Secret vault on other supported Cloud provider) for holding credentials, such as /dev/greenfield/gf-sp-devops/secrets
- IAM role with permission to S3 bucket and secret valut, and binding the role to the ServiceAccount used by SP pods.
- Use the following field names in AWS Secrets Manager. Replace placeholders inside the vault, never in Git. Generate distinct signing keys for each role.
```json
{
    "SP_DB_USER":"<sp-db-user>",
    "SP_DB_PASSWORD":"<sp-db-password>",
    "SP_DB_ADDRESS":"<sp-db-address>",
    "SP_DB_DATABASE":"<sp-db-database>",
    "BLOCK_SYNCER_DSN":"<block-syncer-dsn>",
    "BLOCK_SYNCER_DSN_SWITCHED":"<block-syncer-dsn-switched>",
    "BS_DB_USER":"<bs-db-user>",
    "BS_DB_PASSWORD":"<bs-db-password>",
    "BS_DB_ADDRESS":"<bs-db-address>",
    "BS_DB_DATABASE":"<bs-db-database>",
    "BS_DB_SWITCHED_USER":"<bs-db-switched-user>",
    "BS_DB_SWITCHED_PASSWORD":"<bs-db-switched-password>",
    "BS_DB_SWITCHED_ADDRESS":"<bs-db-switched-address>",
    "BS_DB_SWITCHED_DATABASE":"<bs-db-switched-database>",
    "SIGNER_OPERATOR_PRIV_KEY":"<signer-operator-priv-key>",
    "SIGNER_FUNDING_PRIV_KEY":"<signer-funding-priv-key>",
    "SIGNER_APPROVAL_PRIV_KEY":"<signer-approval-priv-key>",
    "SIGNER_SEAL_PRIV_KEY":"<signer-seal-priv-key>",
    "SIGNER_GC_PRIV_KEY":"<signer-gc-priv-key>",
    "AWS_ACCESS_KEY":"<aws-access-key>",
    "AWS_SECRET_KEY":"<aws-secret-key>",
    "BUCKET_URL":"<bucket-url>",
    "P2P_PRIVATE_KEY":"<p2p-private-key>"
    }
```
