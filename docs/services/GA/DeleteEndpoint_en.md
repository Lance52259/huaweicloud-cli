# DeleteEndpoint

This API is used to delete an endpoint.

- Service: GA (GA)
- API Version: v1
- Request: `DELETE /v1/endpoint-groups/{{endpoint_group_id}}/endpoints/{{endpoint_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --endpoint_group_id
    required    string    path    Specifies the endpoint group ID.
  --endpoint_id
    required    string    path    Specifies the endpoint ID.
```

## Examples

```bash
hcloud GA DeleteEndpoint --cli-profile=profileName --endpoint_group_id=value --endpoint_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
