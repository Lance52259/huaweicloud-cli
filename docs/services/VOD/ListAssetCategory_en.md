# ListAssetCategory

Queries a specified category and its subcategories

- Service: VOD (VOD)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/asset/category`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --id
    required    integer    query    Video category ID.
    
    If this parameter is set to 0, all level-1 categories are queried.
```

## Examples

```bash
hcloud VOD ListAssetCategory --cli-profile=profileName --project_id=value --id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    string    Category ID.
  [N].name
    string    Category name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "children": [
      {
        "children": [],
        "id": "335",
        "name": "TV"
      }
    ],
    "id": "334",
    "name": "Movie"
  }
]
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
