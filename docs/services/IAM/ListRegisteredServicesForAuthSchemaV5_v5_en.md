# ListRegisteredServicesForAuthSchemaV5

This API is used to list registered cloud services.

- Service: IAM (IAM)
- API Version: v5
- Request: `GET /v5/authorization-schemas/registered-services`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    Number of records displayed on each page. The value ranges from 1 to 200. The default value is 100.
  --marker
    optional    string    query    Pagination marker. The value contains 4 to 400 characters, including only letters, digits, and the following special characters: +/=-_
```

## Examples

```bash
hcloud IAM ListRegisteredServicesForAuthSchemaV5/v5 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  service_codes.[N]
    array<string>    Service name abbreviation.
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
    "current_count": 2,
    "next_marker": "marker"
  },
  "service_codes": [
    "service1",
    "service2"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
