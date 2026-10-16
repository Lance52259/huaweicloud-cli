# ListCategory

This API is used to obtain job directories.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/quality/categories`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio Workspace ID
  --limit
    optional    integer    query    Number of records on each page. The maximum value is **100**.
  --offset
    optional    integer    query    Pagination offset
```

## Examples

```bash
hcloud DataArtsStudio ListCategory --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    integer    Catalog ID. The ID of the root catalog is **0**.
  [N].name
    string    Name
  [N].type
    string    Type. The value can be **built_in** or **user-defined**.
  [N].pid
    string    Parent catalog ID
  [N].sub_categories.[N].id
    integer    Catalog ID. The ID of the root catalog is **0**.
  [N].sub_categories.[N].name
    string    Name
  [N].sub_categories.[N].type
    string    Type. The value can be **built_in** or **user-defined**.
  [N].sub_categories.[N].pid
    string    Parent catalog ID
  [N].sub_categories.[N].sub_categories
    object    Sub-catalog
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "id": 0,
    "name": "All",
    "pid": "-1",
    "sub_categories": [
      {
        "id": 1012384968858652700,
        "name": "qwe",
        "pid": "0",
        "sub_categories": [],
        "type": "user-defined"
      }
    ],
    "type": "built_in"
  }
]
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
