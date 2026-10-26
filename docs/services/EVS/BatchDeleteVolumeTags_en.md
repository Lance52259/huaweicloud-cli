# BatchDeleteVolumeTags

This API is used to batch delete tags from a specified EVS disk.

- Service: EVS (EVS)
- API Version: v2
- Request: `POST 01 /v2/{{project_id}}/cloudvolumes/{{volume_id}}/tags/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --volume_id
    required    string    path    The disk ID.
  --action
    required    string    body    The operation. The value can be as follows:
    
    **delete**: Delete tags.
  --tags.[N].key
    required    string    body    The tag key.
```

## Examples

```bash
hcloud EVS BatchDeleteVolumeTags --cli-profile=profileName --project_id=value --volume_id=value --action=value --tags.[N].key=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
