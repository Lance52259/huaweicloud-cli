# ListAllPops

This API is used to query the PoP list.

- Service: GA (GA)
- API Version: v1
- Request: `GET /v1/pops`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    Specifies the number of resources on each page. If this parameter is not specified, the default value is **500**.
  --marker
    optional    string    query    The ID of the resource from which pagination query starts, that is, the ID of the last resource on the previous page. If the parameter is not specified, only resources on the first page are queried.
    This parameter must be used together with **limit**.
```

## Examples

```bash
hcloud GA ListAllPops --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  pops.[N].id
    string    The access point ID.
  page_info.next_marker
    string    Specifies the marker of the next page. If this parameter is left empty, the resource is on the last page.
  page_info.current_count
    integer    Specifies the number of resources on the current list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 10,
    "next_marker": "singapore1"
  },
  "pops": [
    {
      "id": "hongkong1"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
