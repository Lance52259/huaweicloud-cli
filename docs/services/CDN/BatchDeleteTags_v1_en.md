# BatchDeleteTags

This API is used to delete a resource tag.

- Service: CDN (CDN)
- API Version: v1
- Request: `POST /v1.0/cdn/configuration/tags/batch-delete`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resource_id
    required    string    body    Resource ID.
      > Domain name ID.
  --tags.[N]
    required    array<string>    body    Key list.
```

## Examples

1. Run `hcloud CDN BatchDeleteTags/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN BatchDeleteTags/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "resource_id": "value",
    "tags": [
      {}
    ]
  }
}
```

```bash
hcloud CDN BatchDeleteTags/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
