# CopyCheckpoint

This API is used to replicate a restore point.

- Service: CBR (CBR)
- API Version: v1
- Request: `POST /v3/{{project_id}}/checkpoints/replicate`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --replicate.destination_project_id
    required    string    body    ID of the replication destination project
  --replicate.destination_region
    required    string    body    ID of the replication destination region
  --replicate.destination_vault_id
    required    string    body    ID of the vault in the replication destination region
  --replicate.vault_id
    required    string    body    Vault ID (UUID)
  --replicate.auto_trigger
    optional    boolean    body    Whether to automatically trigger replication this time. The default value is **false**, indicating the replication needs to be manually triggered.
  --replicate.cross_account_urn
    optional    string    body    The target account's replication vault ID, which is required for cross-account replication.
  --replicate.enable_acceleration
    optional    boolean    body    Whether to enable the acceleration function to shorten the time spent on cross-region replication.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR CopyCheckpoint --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR CopyCheckpoint --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "replicate": {
      "auto_trigger": true,
      "cross_account_urn": "string",
      "destination_project_id": "string",
      "destination_region": "string",
      "destination_vault_id": "string",
      "enable_acceleration": true,
      "vault_id": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBR CopyCheckpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  replication.backups.[N].backup_id
    string    ID of the source backup used for replication
  replication.backups.[N].replication_record_id
    string    Replication record ID
  replication.destination_project_id
    string    ID of the replication destination project
  replication.destination_region
    string    Replication destination region
  replication.destination_vault_id
    string    ID of the vault in the replication destination region
  replication.project_id
    string    ID of the project where replication is performed
  replication.provider_id
    string    Backup provider ID, which specifies whether the backup object is a server or disk
  replication.source_region
    string    Replication source region
  replication.vault_id
    string    Vault ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "replication": {
    "backups": [
      {
        "backup_id": "7558e1a3-7046-4787-95cd-14b0ad0642a8",
        "replication_record_id": "de128dfa-5451-4905-9c11-8fc842b2f41e"
      },
      {
        "backup_id": "6df2b54c-dd62-4059-a07c-1b8f24f2725d",
        "replication_record_id": "892a7d1e-17c8-4751-ad75-cfbed7051857"
      },
      {
        "backup_id": "aa00034d-ef40-443d-ab7a-dc846d988cdf",
        "replication_record_id": "8bf5ce8f-bfa1-4d57-98de-d6159ab9d86d"
      }
    ],
    "destination_project_id": "68589cac08274b82b4e254268a3862d8",
    "destination_region": "region2",
    "destination_vault_id": "0ca3eb86-8800-46da-9c37-9d657a825274",
    "project_id": "4229d7a45436489f8c3dc2b1d35d4987",
    "provider_id": "0daac4c5-6707-4851-97ba-169e36266b66",
    "source_region": "region1",
    "vault_id": "3b5816b5-f29c-4172-9d9a-76c719a659ce"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
