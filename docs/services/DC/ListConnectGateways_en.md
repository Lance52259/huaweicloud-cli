# ListConnectGateways

This API is used to query the list of connect gateways.

- Service: DC (DC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dcaas/connect-gateways`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --ext_fields.[N]
    optional    array<string>    query    show response ext-fields
  --fields.[N]
    optional    array<string>    query    Specifies the list of fields to be displayed.
  --id.[N]
    optional    array<string>    query    Specifies the resource ID for querying instances.
  --limit
    optional    integer    query    Specifies the number of records returned on each page.
    Value range: 1 to 2000
  --marker
    optional    string    query    Specifies the ID of the last resource record on the previous page. If this parameter is left blank, the first page is queried.
    This parameter must be used together with **limit**.
  --name.[N]
    optional    array<string>    query    Specifies the resource name for querying instances. You can specify multiple names.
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

1. Run `hcloud DC ListConnectGateways --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC ListConnectGateways --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "ext_fields.[N]": [
      "value1"
    ],
    "fields.[N]": [
      "value1"
    ],
    "id.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name.[N]": [
      "value1"
    ],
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

```bash
hcloud DC ListConnectGateways --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  connect_gateways
    array    -
  connect_gateways.access_site
    string    Specifies the access site of the connect gateway.
  connect_gateways.address_family
    string    Specifies the address family.
    
    - **ipv4**: Only IPv4 is supported.
    - **dual**: IPv4 and IPv6 are supported.
  connect_gateways.bgp_asn
    integer    Specifies the BGP ASN.
  connect_gateways.created_time
    string    Specifies the time when the connect gateway was created.
  connect_gateways.current_geip_count
    integer    Specifies the number of global EIPs bound to the connect gateway.
  connect_gateways.description
    string    Provides supplementary information about the connect gateway.
  connect_gateways.gateway_site
    string    Specifies the gateway location.
  connect_gateways.gcb_id
    string    Specifies the global connection bandwidth ID.
  connect_gateways.id
    string    Specifies the unique ID of the connect gateway.
  connect_gateways.name
    string    Specifies the gateway name.
  connect_gateways.status
    string    Specifies the connect gateway status.
    
    - **DOWN**: The connect gateway is not in use or the associated device goes down.
    - **ACTIVE**: The connect gateway is normal.
    - **ERROR**: The connect gateway is abnormal.
  connect_gateways.tenant_id
    string    Specifies the tenant ID.
  connect_gateways.updated_time
    string    Specifies the time when the connect gateway was updated.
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
    integer    Total records count.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connect_gateways": [
    {
      "access_site": "string",
      "address_family": "ipv4",
      "bgp_asn": 0,
      "created_time": "string",
      "current_geip_count": 0,
      "description": "string",
      "gateway_site": "string",
      "gcb_id": "string",
      "id": "string",
      "name": "string",
      "status": "string",
      "tenant_id": "string",
      "updated_time": "string"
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
