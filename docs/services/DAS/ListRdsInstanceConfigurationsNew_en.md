# ListRdsInstanceConfigurationsNew

query RDS instance parameters

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/get-rds-instance-configurations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    query    Instance ID
```

## Examples

```bash
hcloud DAS ListRdsInstanceConfigurationsNew --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].restart_required
    boolean    whether restart is required
  [N].readonly
    boolean    whether read-only
  [N].name
    string    parameter name
  [N].value
    string    parameter value
  [N].value_range
    string    parameter range
  [N].type
    string    parameter type
  [N].description
    string    parameter description
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "description": "string",
    "name": "string",
    "readonly": true,
    "restart_required": true,
    "type": "string",
    "value": "string",
    "value_range": "string"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
