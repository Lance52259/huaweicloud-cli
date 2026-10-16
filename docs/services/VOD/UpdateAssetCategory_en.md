# UpdateAssetCategory

Modifies a media file category

- Service: VOD (VOD)
- API Version: v1
- Request: `PUT /v1.0/{{project_id}}/asset/category`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --id
    required    integer    body    Media file category ID.
  --name
    required    string    body    Media file category name
```

## Examples

```bash
hcloud VOD UpdateAssetCategory --cli-profile=profileName --project_id=value --id=1 --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    Media file category name.
  parent_id
    integer    Parent category ID.
    The parent ID of the level-1 category is 0.
  id
    integer    Media file category ID.
  level
    integer    Media file category level.
    
    Possible values:
    - 1: level-1 category
    - 2: level-2 category
    - 3: level-3 category
  projectId
    string    Project ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": 334,
  "level": 1,
  "name": "film",
  "parent_id": 0,
  "projectId": "58411d8df90649a39b75d75b54e01358"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
