# BatchCreateVolumeTags

This API is used to batch add tags for a specified EVS disk.

When adding tags, if a tag key is consistent with an existing one, the new tag will overwrite the existing tag.
A maximum of 10 tags can be created for a disk.

- Service: EVS (EVS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/cloudvolumes/{{volume_id}}/tags/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --volume_id
    required    string    path    The disk ID.
  --action
    required    string    body    The operation. The value can be as follows:
    
    **create**: Add tags.
  --tags.[N].key
    required    string    body    The tag key.
    It can contain 1 to 64 characters, including only letters, digits, underscores (_), hyphens (-), and periods (.).
  --tags.[N].value
    required    string    body    The tag key.
    It can contain 1 to 64 characters, including only letters, digits, underscores (_), hyphens (-), and periods (.).
```

## Examples

1. Run `hcloud EVS BatchCreateVolumeTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EVS BatchCreateVolumeTags --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "volume_id": "value"
  }
}
```

```bash
hcloud EVS BatchCreateVolumeTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
