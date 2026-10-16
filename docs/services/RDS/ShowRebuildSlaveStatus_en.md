# ShowRebuildSlaveStatus

Query the status of the rebuilt slave machine

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/rebuild`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Parameter Explanation**:
    
    Instance ID
    
    **Constraints**:
    
    Not applicable.
    
    **Value Range**:
    
    Not applicable.
    
    **Default Value**:
    
    Not applicable.
```

## Examples

```bash
hcloud RDS ShowRebuildSlaveStatus --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_id": "08dbfde762034d5a9ace8f73c156e2e5in01",
  "last_rebuild_time": "1753108385638",
  "next_rebuild_time": "1753367585638",
  "workflow_id": "159a2a0a-c9a6-49b8-8e15-72e2ed2cad59"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
