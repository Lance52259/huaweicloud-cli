# ImportBackup

This API is used to synchronize on-premises VMware backups.

- Service: CBR (CBR)
- API Version: v1
- Request: `POST /v3/{{project_id}}/backups/sync`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --sync.[N].backup_id
    required    string    body    Backup ID
  --sync.[N].backup_name
    required    string    body    Backup name
  --sync.[N].bucket_name
    required    string    body    Bucket name
  --sync.[N].created_at
    required    integer    body    Backup time, in seconds. For example, **1548898428**.
  --sync.[N].image_path
    required    string    body    Path to the backup chain on the storage unit
  --sync.[N].resource_id
    required    string    body    ID of the object to be backed up
  --sync.[N].resource_name
    required    string    body    Backup object name
  --sync.[N].resource_type
    required    string    body    Resource type of the backup object
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR ImportBackup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR ImportBackup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "sync": [
      {
        "backup_id": "string",
        "backup_name": "string",
        "bucket_name": "string",
        "created_at": 0,
        "image_path": "string",
        "resource_id": "string",
        "resource_name": "string",
        "resource_type": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBR ImportBackup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  sync.[N].backup_id
    string    Backup ID
  sync.[N].operation_log_id
    string    Import task ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sync": [
    {
      "backup_id": "1f9e6b47-7655-4a19-b563-21b4ef023025",
      "operation_log_id": "154f0a9d-ba53-4e91-a3e2-a918710a9e0d"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
