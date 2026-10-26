# DeleteGcbResourceTag

This API is used to delete a tag from a global connection bandwidth.

- Service: CC (CC)
- API Version: v3
- Request: `DELETE /v3/gcb/{{resource_id}}/tags/{{tag_key}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --resource_id
    required    string    path    Unique identifier of a resource.
  --tag_key
    required    string    path    Key of the tag to be deleted.
```

## Examples

```bash
hcloud CC DeleteGcbResourceTag/v3 --cli-profile=profileName --resource_id=value --tag_key=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
