# ModifyDbAgentJob

This API is used to modify an agent job for a DB instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/db-jobs/{{job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --job_id
    required    string    path    Job ID.
  --profile_id
    required    string    body    Profile ID.
```

## Examples

1. Run `hcloud RDS ModifyDbAgentJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ModifyDbAgentJob --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "profile_id": "value"
  },
  "path": {
    "instance_id": "value",
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS ModifyDbAgentJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agent_type": "snapshot",
  "is_enabled": true,
  "is_exist_failure": true,
  "job_id": "BC809208-4C1E-44DC-AF98-48E71B374440",
  "job_name": "Distribution clean up: distribution",
  "profile_id": "1",
  "profile_name": "Default agent profile",
  "run_status": "1"
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
