# ListAllTags

Query tags of all resources under the current account. The current user must have the resourcecenter::listResourceTag permission.

- Service: RC (RC)
- API Version: v1
- Request: `GET /v1/resource-center/all-resources/tags`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --key
    optional    string    query    Tag key name
  --limit
    optional    integer    query    Maximum number of items to return。
  --marker
    optional    string    query    Pagination parameter, use the marker returned in the previous request as input to get the current page
```

## Examples

```bash
hcloud RC ListAllTags --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Tag key
  tags.[N].value.[N]
    array<string>    Tag value
  page_info.current_count
    integer    Number of resources on the current page
  page_info.next_marker
    string    Marker for the next page
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": null
  },
  "tags": [
    {
      "key": "chloe",
      "value": [
        "a",
        "b"
      ]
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
