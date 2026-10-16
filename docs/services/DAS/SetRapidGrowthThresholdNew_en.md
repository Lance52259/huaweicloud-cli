# SetRapidGrowthThresholdNew

set rapid growth threshold

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/space/set-rapid-growth-threshold`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --engine_type
    required    string    body    database engine type
  --threshold
    required    integer    body    threshold
```

## Examples

```bash
hcloud DAS SetRapidGrowthThresholdNew --cli-profile=profileName --project_id=value --instance_id=value --engine_type=value --threshold=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    whether successful
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
