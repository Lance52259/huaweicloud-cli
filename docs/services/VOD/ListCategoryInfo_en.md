# ListCategoryInfo

##Typical Scenarios##
  This API is used to query a specified category and its subcategories.

- Service: VOD (VOD)
- API Version: v1
- Request: `GET /v2/{{project_id}}/asset/categories`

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
    required    array<integer>    query    Video category ID. A maximum of 10 category IDs can be queried at a time. If the value is **0**, all level-1 categories are queried.
```

## Examples

1. Run `hcloud VOD ListCategoryInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD ListCategoryInfo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "id": [
      "value1"
    ]
  }
}
```

```bash
hcloud VOD ListCategoryInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    integer    ID of the category to be queried. The value **-1** indicates other categories.
  [N].name
    string    Name of the category to be queried.
  [N].sub_categories.[N].id
    integer    ID of the category to be queried.
  [N].sub_categories.[N].name
    string    Name of the category to be queried.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "id": 0,
    "name": "",
    "sub_categories": [
      {
        "id": 123,
        "name": ""
      },
      {
        "id": 124,
        "name": ""
      }
    ]
  },
  {
    "id": 1,
    "name": "",
    "sub_categories": [
      {
        "id": 234,
        "name": ""
      },
      {
        "id": 235,
        "name": ""
      }
    ]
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
