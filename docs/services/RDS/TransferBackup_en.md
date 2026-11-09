# TransferBackup

Transferring Backups to an OBS Bucket

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/backups/transfer`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --backups.[N]
    required    array<string>    body    List of backup IDs
  --destination
    required    string    body    Name of the destination OBS bucket
  --instance_id
    required    string    body    Instance ID
  --prefix
    optional    string    body    Prefix of the storage location in the destination OBS bucket
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS TransferBackup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS TransferBackup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "backups": [
      {}
    ],
    "destination": "value",
    "instance_id": "value",
    "prefix": "test\\"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS TransferBackup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "backupId": "38e7f95bc332408e9b4d6409fc28f9a0br01",
      "jobId": "9b0b2a50-e2ea-468a-90ce-a777217b7570",
      "status": "Success"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
