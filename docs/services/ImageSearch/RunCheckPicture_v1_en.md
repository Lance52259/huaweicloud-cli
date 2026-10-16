# RunCheckPicture

This API is used to check whether an image exists in the image library using its image path.

- Service: ImageSearch (ImageSearch)
- API Version: v1
- Request: `POST /v1/{{project_id}}/{{instance_name}}/image/check`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_name
    required    string    path    Instance name.
  --path
    optional    string    body    Image URL, which is used as the ID of an image in the image library.
```

## Examples

```bash
hcloud ImageSearch RunCheckPicture/v1 --cli-profile=profileName --project_id=value --instance_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  exist
    string    Calling result when the API is successfully called. This parameter is unavailable when the API fails to be called.
    - **true** indicates that the queried image exists in the image index library.
    - **false** indicates that the queried image does not exist in the image index library.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "exist": "true"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "IS.0003",
  "error_msg": "Arguments of path can not be null."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
