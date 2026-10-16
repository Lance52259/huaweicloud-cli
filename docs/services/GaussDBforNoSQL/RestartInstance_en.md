# RestartInstance

This API is used to restart an instance or a node.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/restart`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --node_id
    optional    string    body    **Definition**
    ID of a node to be restarted.
    Only GeminiDB Redis instances with cloud native storage can be restarted based on the node ID.
    If this parameter is not specified, the entire instance is restarted.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud GaussDBforNoSQL RestartInstance --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "f85104b5-4a9c-4e0f-9505-fc5409d8f7ae"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
