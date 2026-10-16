# SetTransferPolicy

Configuring an Automatic Transfer Policy

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/backups/transfer/policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --policy.[N].backup_type
    optional    string    body    Type of backups to be transferred
    snapshot:manual backup
    db:automated backup
    log:incremental backup
  --policy.[N].destination
    optional    string    body    Destination bucket
  --policy.[N].period
    optional    string    body    Automatic transfer period
  --policy.[N].prefix
    optional    string    body    Prefix of the storage location in the destination OBS bucket
```

## Examples

1. Run `hcloud RDS SetTransferPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS SetTransferPolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "policy": [
      {
        "backup_type": "value",
        "destination": "value",
        "period": "value",
        "prefix": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS SetTransferPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
