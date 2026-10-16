# ListStoredQueries

List Resource Query Language

- Service: RC (RC)
- API Version: v1
- Request: `GET /v1/resource-center/stored-queries`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    integer    query    Maximum number of items to return
  --marker
    optional    string    query    Pagination parameter, use the marker returned in the previous request as input to get the current page
  --name
    optional    string    query    ResourceQL name
```

## Examples

```bash
hcloud RC ListStoredQueries --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  page_info
    string    -
  page_info.current_count
    integer    Number of resources on the current page
  page_info.next_marker
    string    Marker for the next page
  value
    array    Stored query list
  value.created
    string    ResourceQL creation time
  value.description
    string    ResourceQL description
  value.expression
    string    ResourceQL expression
  value.id
    string    ResourceQL ID
  value.name
    string    ResourceQL name
  value.updated
    string    ResourceQL update time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  },
  "value": [
    {
      "created": "string",
      "description": "string",
      "expression": "string",
      "id": "string",
      "name": "string",
      "updated": "string"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
