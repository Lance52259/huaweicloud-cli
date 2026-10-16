# RestoreLogReplayDatabase

Delivering Restoration Delayed Database Read-only to the Primary DB Instance

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/log-replay/database`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --databases.[N].new_name
    required    string    body    Name of the new database after restoration
  --databases.[N].old_name
    required    string    body    Name of the original database to be restored
```

## Examples

1. Run `hcloud RDS RestoreLogReplayDatabase --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS RestoreLogReplayDatabase --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "databases": [
      {
        "new_name": "value",
        "old_name": "value"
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
hcloud RDS RestoreLogReplayDatabase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "8465d1fb-20a8-48e6-9c9b-3d1958ecbb9e"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200005",
  "error_msg": "Parameter error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
