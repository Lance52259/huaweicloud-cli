# UpdatePostgresqlParameterValue

Modifies the value of an instance specified parameter.

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/parameter/{{name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    language
  --instance_id
    required    string    path    Instance ID
  --name
    required    string    path    Parameter Name
  --value
    required    string    body    parameter value.
```

## Examples

1. Run `hcloud RDS UpdatePostgresqlParameterValue --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS UpdatePostgresqlParameterValue --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "value": "value"
  },
  "path": {
    "instance_id": "value",
    "name": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS UpdatePostgresqlParameterValue --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "e7a7535b-eb9b-45ac-a83a-020dc5016d94",
  "restart_required": true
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
