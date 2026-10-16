# ShowVolumeTags

This API is used to query the tags of a specified EVS disk.

- Service: EVS (EVS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cloudvolumes/{{volume_id}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --volume_id
    required    string    path    The disk ID.
```

## Examples

```bash
hcloud EVS ShowVolumeTags --cli-profile=profileName --project_id=value --volume_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  sys_tags.[N].key
    string    The tag key.
    It can contain 1 to 64 characters, including only letters, digits, underscores (_), hyphens (-), and periods (.).
  sys_tags.[N].value
    string    The tag key.
    It can contain 1 to 64 characters, including only letters, digits, underscores (_), hyphens (-), and periods (.).
  tags.[N].key
    string    The tag key.
    It can contain 1 to 64 characters, including only letters, digits, underscores (_), hyphens (-), and periods (.).
  tags.[N].value
    string    The tag key.
    It can contain 1 to 64 characters, including only letters, digits, underscores (_), hyphens (-), and periods (.).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "key1",
      "value": "value1"
    },
    {
      "key": "key2",
      "value": "value2"
    }
  ]
}
```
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
