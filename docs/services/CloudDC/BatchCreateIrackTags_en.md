# BatchCreateIrackTags

This API is used to batch create resource tags.

- Service: CloudDC (CloudDC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/iracks/{{id}}/tags/create`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    Resource ID.
  --tags.[N].key
    optional    string    body    Tag key. The value can contain up to 128 characters.
    The key must comply with the Huawei character set specifications.
  --tags.[N].value
    optional    string    body    Value. Each value can contain up to 255 characters.
```

## Examples

```bash
hcloud CloudDC BatchCreateIrackTags --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
