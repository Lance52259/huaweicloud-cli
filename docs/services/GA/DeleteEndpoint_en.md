# DeleteEndpoint

This API is used to delete an endpoint.

- Service: GA (GA)
- API Version: v1
- Request: `DELETE /v1/endpoint-groups/{{endpoint_group_id}}/endpoints/{{endpoint_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
