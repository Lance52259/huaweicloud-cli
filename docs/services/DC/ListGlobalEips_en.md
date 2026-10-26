# ListGlobalEips

This API is used to query the global EIPs bound to a connect gateway.

- Service: DC (DC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dcaas/connect-gateways/{{connect_gateway_id}}/binding-global-eips`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connect_gateway_id
    required    string    path    Specifies the connect gateway ID.
  --ext_fields.[N]
    optional    array<string>    query    show response ext-fields
  --fields.[N]
    optional    array<string>    query    Specifies the list of fields to be displayed.
  --global_eip_id.[N]
    optional    array<string>    query    Specifies the global EIP ID.
  --global_eip_segment_id.[N]
    optional    array<string>    query    Specifies the ID of the global EIP range.
  --limit
    optional    integer    query    Specifies the number of records returned on each page.
    Value range: 1 to 2000
  --marker
    optional    string    query    Specifies the ID of the last resource record on the previous page. If this parameter is left blank, the first page is queried.
    This parameter must be used together with **limit**.
  --offset
    optional    integer    query    Specifies the pagination offset.
  --page_reverse
    optional    boolean    query    Specifies the pagination parameter.
  --sort_dir.[N]
    optional    array<string>    query    Specifies the sorting order of returned results. There are two options: **asc** (default) and **desc**.
  --sort_key
    optional    string    query    Specifies the sorting field.
  --status.[N]
    optional    array<string>    query    Specifies the status by which instances are filtered.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC ListGlobalEips --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC ListGlobalEips --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "connect_gateway_id": "value",
    "project_id": "value"
  },
  "query": {
    "ext_fields.[N]": [
      "value1"
    ],
    "fields.[N]": [
      "value1"
    ],
    "global_eip_id.[N]": [
      "value1"
    ],
    "global_eip_segment_id.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "page_reverse": true,
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key": "value",
    "status.[N]": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC ListGlobalEips --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  global_eips
    array    Lists the bound global EIPs.
  global_eips.address_family
    string    Specifies the address family of the global EIP.
  global_eips.cidr
    string    Specifies the global EIP and its subnet mask.
  global_eips.created_time
    string    Specifies the time when the global EIP was bound.
  global_eips.error_message
    string    Specifies the cause of the failure to bind the global EIP.
  global_eips.gcb_id
    string    Specifies the global connection bandwidth ID.
  global_eips.global_eip_id
    string    Specifies the global EIP ID.
  global_eips.global_eip_segment_id
    string    Specifies the ID of the global EIP range.
  global_eips.ie_vtep_ip
    string    Specifies the VTEP IP address of the CloudPond cluster.
  global_eips.status
    string    Specifies whether the global EIP has been bound.
  global_eips.type
    string    Specifies the global EIP type. The value can be **IP_ADDRESS** or **IP_SEGMENT**.
  page_info
    string    -
  page_info.current_count
    integer    Specifies the number of resources in the current list.
  page_info.next_marker
    string    Specifies the marker of the next page. The value is the resource UUID. If the value is empty, the resource is on the last page.
  page_info.previous_marker
    string    Specifies the marker of the previous page. The value is the resource UUID.
  request_id
    string    Specifies the request ID.
  total_count
    integer    Specifies the total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "global_eips": [
    {
      "address_family": "string",
      "cidr": "string",
      "created_time": "string",
      "error_message": "string",
      "gcb_id": "string",
      "global_eip_id": "string",
      "global_eip_segment_id": "string",
      "ie_vtep_ip": "string",
      "status": "ACTIVE",
      "type": "IP_ADDRESS"
    }
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string",
    "previous_marker": "string"
  },
  "request_id": "string",
  "total_count": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
