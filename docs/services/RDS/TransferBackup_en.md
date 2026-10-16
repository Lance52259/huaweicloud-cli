# TransferBackup

Transferring Backups to an OBS Bucket

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/backups/transfer`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud RDS TransferBackup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS TransferBackup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "backups": [
      {}
    ],
    "destination": "value",
    "instance_id": "value",
    "prefix": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS TransferBackup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
