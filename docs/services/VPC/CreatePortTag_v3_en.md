# CreatePortTag

This API is used to add a tag to a specified port. This is an idempotent API. When you add tags, if there are duplicate keys in the request body, an error is reported. Duplicate keys are not allowed. If a key already exists, its value will be overwritten by the new value.

- Service: VPC (VPC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/ports/{{port_id}}/tags`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --port_id
    required    string    path    The unique ID of a port. The value is a string in UUID format. The port with a given ID must exist.
  --tag.key
    required    string    body    Tag key.
    The key of the same resource must be unique.
  --tag.value
    required    string    body    Tag value
```

## Examples

```bash
hcloud VPC CreatePortTag/v3 --cli-profile=profileName --project_id=value --port_id=value --tag.key=value --tag.value=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
