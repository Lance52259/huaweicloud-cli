# ListTransitIps

This API is to query transit IP addresses.

- Service: NAT (NAT)
- API Version: v2
- Request: `GET /v3/{{project_id}}/private-nat/transit-ips`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    array<string>    query    Specifies the ID of the enterprise project that is associated with the transit IP address when the transit IP address is being assigned.
  --gateway_id
    optional    array<string>    query    Specifies the ID of the private NAT gateway associated with the transit IP address.
  --id
    optional    array<string>    query    Specifies the ID of the transit IP address.
  --ip_address
    optional    array<string>    query    Specifies the transit IP address.
  --limit
    optional    integer    query    Specifies the number of records displayed on each page.
    The value ranges from 1 to 2000.
    Default value: 2000
  --marker
    optional    string    query    Specifies the start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
    The value is obtained from next_marker or previous_marker in PageInfo queried last time.
  --network_interface_id
    optional    array<string>    query    Specifies the network interface ID of the transit IP address.
  --page_reverse
    optional    boolean    query    Specifies whether to query resources on the previous page.
  --transit_subnet_id
    optional    array<string>    query    Specifies the transit subnet ID.
  --virsubnet_id
    optional    array<string>    query    Specifies the subnet ID of the current tenant.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud NAT ListTransitIps --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud NAT ListTransitIps --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": [
      "value1"
    ],
    "gateway_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "ip_address": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "network_interface_id": [
      "value1"
    ],
    "page_reverse": true,
    "transit_subnet_id": [
      "value1"
    ],
    "virsubnet_id": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud NAT ListTransitIps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  transit_ips.[N].id
    string    Specifies the ID of the transit IP address.
  transit_ips.[N].project_id
    string    Specifies the project ID.
  transit_ips.[N].network_interface_id
    string    Specifies the network interface ID of the transit IP address.
  transit_ips.[N].ip_address
    string    Specifies the transit IP address.
  transit_ips.[N].created_at
    string    Specifies when the transit IP address was assigned. It is a UTC time in the yyyy-mm-ddThh:mm:ssZ format.
  transit_ips.[N].updated_at
    string    Specifies when the transit IP address was updated. It is a UTC time in the yyyy-mm-ddThh:mm:ssZ format.
  transit_ips.[N].virsubnet_id
    string    Specifies the subnet ID of the current tenant. Constraint: Either this parameter or transit_subnet_id must be specified. The default value is an empty string.
  transit_ips.[N].tags.[N].key
    string    Specifies any tag that is not included. Each tag can contain a maximum of 10 keys, and each key can contain a maximum of 10 values. The structure body cannot be missing, and the key cannot be left blank or set to an empty string. Keys must be unique and values of a key must be unique. Resources not identified by different keys are in OR relationship, and values in one tag are in OR relationship. If no filtering condition is specified, full data is returned.
  transit_ips.[N].tags.[N].value
    string    Specifies the request ID.
  transit_ips.[N].gateway_id
    string    Specifies the ID of the private NAT gateway associated with the transit IP address.
  transit_ips.[N].enterprise_project_id
    string    Specifies the ID of the enterprise project that is associated with the transit IP address when the transit IP address is being assigned.
  transit_ips.[N].status
    string    Specifies the transit IP address status.
    The value can be:
    - ACTIVE: The transit IP address is running properly.
    - FROZEN: The transit IP address is frozen.
    - INACTIVE: The transit IP address is inactive.
  page_info.next_marker
    string    Specifies the ID of the last record in this query, which can be used in the next query.
  page_info.previous_marker
    string    Specifies the ID of the first record in the pagination query result. When page_reverse is set to true, this parameter is used together to query resources on the previous page.
  page_info.current_count
    integer    Specifies the ID of the last record in the pagination query result. It is usually used to query resources on the next page.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 2,
    "previous_marker": "56a18bb5-5861-4eaf-a284-b7fbdaf6502f,"
  },
  "request_id": "747a911c17067a39692f75ac146fb47e",
  "transit_ips": [
    {
      "created_at": "2019-04-29T03:41:59",
      "enterprise_project_id": "2759da7b-8015-404c-ae0a-a389007b0e2a",
      "gateway_id": "521bb3d9-8bed-4c6c-9ee8-669bd0620f76",
      "id": "3faa719d-6d18-4ccb-a5c7-33e65a09663e",
      "ip_address": "192.168.1.68",
      "network_interface_id": "c91c43fb-8d66-48df-bfa9-b89053ac3737",
      "project_id": "da261828016849188f4dcc2ef94d9da9",
      "status": "ACTIVE",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ],
      "updated_at": "2019-04-29T03:41:59",
      "virsubnet_id": "49ee5fb5-75bf-4320-946e-b21ef4c9c9c1"
    },
    {
      "created_at": "2019-04-29T02:16:09",
      "enterprise_project_id": "2759da7b-8015-404c-ae0a-a389007b0e2a",
      "gateway_id": "521bb3d9-8bed-4c6c-9ee8-669bd0620f76",
      "id": "a2845109-3b2f-4627-b08f-09a726c0a6e7",
      "ip_address": "192.168.1.58",
      "network_interface_id": "adebbdca-8c26-4c14-b34f-3f53cd2c42f2",
      "project_id": "da261828016849188f4dcc2ef94d9da9",
      "status": "ACTIVE",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ],
      "updated_at": "2019-04-29T02:16:09",
      "virsubnet_id": "333e5fb5-75bf-4320-946e-b21ef4c9c2g5"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
