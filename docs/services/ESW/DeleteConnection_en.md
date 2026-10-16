# DeleteConnection

This API is used to delete a Layer 2 connection if you no longer need it.

- Service: ESW (ESW)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/l2cg/instances/{{instance_id}}/connections/{{connection_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    - **Definition**: ID of a Layer 2 connection.
    - **Constraints**: The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  --instance_id
    required    string    path    - **Definition**: Unique ID of an enterprise switch.
    - **Constraints**: The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
```

## Examples

```bash
hcloud ESW DeleteConnection --cli-profile=profileName --project_id=value --connection_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
