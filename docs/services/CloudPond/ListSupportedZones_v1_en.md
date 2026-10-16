# ListSupportedZones

|-
This API is used to list the areas where CloudPond is supported.
[- This API supports fine-grained permissions for enterprise projects. For details, see ies:zone:list](tag:hws).

- Service: CloudPond (CloudPond)
- API Version: v1
- Request: `GET /v1/{{domain_id}}/zones`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Language of the information returned by the API. The default value is 'zh-cn'.
  --domain_id
    required    string    path    Account ID in the path
  --limit
    optional    integer    query    Page size
  --marker
    optional    string    query    Pagination identifier
  --sort_dir.[N]
    optional    array<string>    query    Sorting order. The options are as follows:
    - desc: descending order
    - asc: ascending order
  --sort_key.[N]
    optional    array<string>    query    Pagination identifier
```

## Examples

1. Run `hcloud CloudPond ListSupportedZones/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudPond ListSupportedZones/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud CloudPond ListSupportedZones/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  page_info
    string    -
  page_info.current_count
    integer    Number of records on the current page
  page_info.next_marker
    string    Next page marker
  zones
    array    Area list.
  zones.code
    string    Area code, for example, CN. The value is case-insensitive and is converted to uppercase letters.
  zones.name
    string    Area name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  },
  "zones": [
    {
      "code": "string",
      "name": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
