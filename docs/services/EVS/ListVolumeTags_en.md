# ListVolumeTags

This API is used to query the details of all EVS disks of a tenant by tag.

- Service: EVS (EVS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cloudvolumes/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud EVS ListVolumeTags --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.{*}.[N]
    array<string>    The tag information of all disks.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": {
    "key_0": [
      "value_0"
    ],
    "key_1": [
      "value_1",
      "value_2",
      "value_3",
      "value_4"
    ]
  }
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
