# ListVirtualInterfaces

This API is used to query all virtual interfaces of a tenant.

- Service: DC (DC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dcaas/virtual-interfaces`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --direct_connect_id.[N]
    optional    array<string>    query    Specifies the connection ID for querying connections.
  --enterprise_project_id.[N]
    optional    array<string>    query    Specifies the enterprise project ID for querying instances.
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
  --sort_dir.[N]
    optional    array<string>    query    Specifies the sorting order of returned results. There are two options: **asc** (default) and **desc**.
  --sort_key
    optional    string    query    Specifies the sorting field.
  --status.[N]
    optional    array<string>    query    Specifies the status by which instances are filtered.
  --vgw_id.[N]
    optional    array<string>    query    Specifies the virtual gateway ID for querying virtual gateways.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC ListVirtualInterfaces --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC ListVirtualInterfaces --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "direct_connect_id.[N]": [
      "value1"
    ],
    "enterprise_project_id.[N]": [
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
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key": "value",
    "status.[N]": [
      "value1"
    ],
    "vgw_id.[N]": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC ListVirtualInterfaces --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "5633df7af874576d819a481c76673236",
  "virtual_interfaces": [
    {
      "address_family": "ipv4",
      "admin_state_up": true,
      "bandwidth": 2,
      "bgp_route_limit": 100,
      "create_time": "2022-08-19T11:28:06.000Z",
      "description": "mytest",
      "direct_connect_id": "4673e339-8412-4ee1-b73e-2ba9cdfa54c1",
      "enable_bfd": false,
      "enable_nqa": false,
      "enterprise_project_id": "0",
      "gateway_id": null,
      "id": "0d0fdf63-f2c4-491c-8866-d504796189be",
      "ies_id": null,
      "lgw_id": null,
      "local_gateway_v4_ip": "1.1.1.1/30",
      "local_gateway_v6_ip": null,
      "name": "vif-0819",
      "priority": "normal",
      "rate_limit": false,
      "reason": null,
      "remote_ep_group": [
        "1.1.2.0/30"
      ],
      "remote_gateway_v4_ip": "1.1.1.2/30",
      "remote_gateway_v6_ip": null,
      "route_limit": 50,
      "service_ep_group": [],
      "service_type": "VGW",
      "status": "ACTIVE",
      "tenant_id": "0605768a3300d5762f82c01180692873",
      "type": "private",
      "update_time": "2022-08-19T11:28:06.000Z",
      "vgw_id": "8a47064a-f34c-4f94-b7fe-cac456c9b37b",
      "vif_peers": [
        {
          "address_family": "ipv4",
          "bgp_asn": null,
          "bgp_md5": null,
          "bgp_route_limit": 100,
          "bgp_status": null,
          "description": "",
          "device_id": "18.9.215.131",
          "enable_bfd": false,
          "enable_nqa": false,
          "id": "c768eb52-12a8-4859-9b43-81194643040c",
          "local_gateway_ip": "1.1.1.1/30",
          "name": "vif-0819",
          "receive_route_num": -1,
          "remote_ep_group": [
            "1.1.2.0/30"
          ],
          "remote_gateway_ip": "1.1.1.2/30",
          "route_mode": "static",
          "service_ep_group": null,
          "status": "ACTIVE",
          "tenant_id": "0605768a3300d5762f82c01180692873",
          "vif_id": "0d0fdf63-f2c4-491c-8866-d504796189be"
        }
      ],
      "vlan": 332
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
