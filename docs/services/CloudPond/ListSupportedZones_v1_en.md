# ListSupportedZones

|-
This API is used to list the areas where CloudPond is supported.
[- This API supports fine-grained permissions for enterprise projects. For details, see ies:zone:list](tag:hws).

- Service: CloudPond (CloudPond)
- API Version: v1
- Request: `GET /v1/{{domain_id}}/zones`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudPond ListSupportedZones/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudPond ListSupportedZones/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudPond ListSupportedZones/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
