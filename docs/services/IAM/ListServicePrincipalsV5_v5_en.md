# ListServicePrincipalsV5

This API is used to obtain all service principals.

- Service: IAM (IAM)
- API Version: v5
- Request: `GET /v5/service-principals`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Language of the returned message. The value can be **zh-cn** or **en-us** and is **zh-cn** by default.
  --limit
    optional    integer    query    Number of records displayed on each page. The value ranges from 1 to 200. The default value is 100.
  --marker
    optional    string    query    Pagination marker. The value contains 4 to 400 characters, including only letters, digits, and the following special characters: +/=-_
```

## Examples

```bash
hcloud IAM ListServicePrincipalsV5/v5 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  service_principals.[N].service_principal
    string    Service principal, which starts with **service.** and is followed by a string of 1 to 56 characters containing only letters, digits, and hyphens (-).
  service_principals.[N].service_catalog
    string    Cloud service name.
  service_principals.[N].display_name
    string    Service principal name for display.
  service_principals.[N].description
    string    Service principal description.
  page_info.next_marker
    string    If this parameter exists, there are subsequent items that are not displayed in the current response body. The value can be used as the pagination marker parameter for the next request to obtain information about the next page. This API can be repeatedly called until this field does not exist.
  page_info.current_count
    integer    Number of items returned on this page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": "marker"
  },
  "service_principals": [
    {
      "description": "description",
      "display_name": "display_name",
      "service_catalog": "XXX",
      "service_principal": "service.xxx"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
