# ListPrivateDnats

This API is used to query DNAT rules.

- Service: NAT (NAT)
- API Version: v2
- Request: `GET /v3/{{project_id}}/private-nat/dnat-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --description
    optional    array<string>    query    Provides supplementary information about the DNAT rule.
  --enterprise_project_id
    optional    array<string>    query    Specifies the ID of the enterprise project that is associated with the DNAT rule when the DNAT rule is being created.
  --gateway_id
    optional    array<string>    query    Specifies the private NAT gateway ID.
  --id
    optional    array<string>    query    Specifies the DNAT rule ID.
  --internal_service_port
    optional    array<string>    query    Specifies the port number of the resource, which can be a compute instance, load balancer (v2 or v3), or virtual IP address.
  --limit
    optional    integer    query    Specifies the number of records displayed on each page.
    The value ranges from 1 to 2000.
    Default value: 2000
  --marker
    optional    string    query    Specifies the start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
    The value is obtained from next_marker or previous_marker in PageInfo queried last time.
  --network_interface_id
    optional    array<string>    query    Specifies the port ID of the resource that the NAT gateway is bound to. The resource can be a compute instance, load balancer (v2 or v3), or virtual IP address.
  --page_reverse
    optional    boolean    query    Specifies whether to query the previous page.
  --private_ip_address
    optional    array<string>    query    Specifies the port IP address that the NAT gateway uses. The resource can be a compute instance, load balancer (v2 or v3), or virtual IP address.
  --protocol
    optional    array<string>    query    Specifies the DNAT rule protocol type.
    TCP, UDP, and ANY are supported.
    The protocol number of TCP, UDP, and ANY are 6, 17, and 0, respectively.
  --transit_ip_id
    optional    array<string>    query    Specifies the ID of the transit IP address.
  --transit_service_port
    optional    array<string>    query    Specifies the port number of the transit IP address.
  --type
    optional    array<string>    query    Specifies the backend resource type of the DNAT rule.
    The type can be:
    - COMPUTE: The backend resource is a compute instance.
    - VIP: The backend resource is a virtual IP address.
    - ELB: The backend resource is a v2 load balancer.
    - ELBv3: The backend resource is a v3 load balancer.
    - CUSTOMIZE: The backend resource is a user-defined IP address.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud NAT ListPrivateDnats --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud NAT ListPrivateDnats --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "description": [
      "value1"
    ],
    "enterprise_project_id": [
      "value1"
    ],
    "gateway_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "internal_service_port": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "network_interface_id": [
      "value1"
    ],
    "page_reverse": true,
    "private_ip_address": [
      "value1"
    ],
    "protocol": [
      "value1"
    ],
    "transit_ip_id": [
      "value1"
    ],
    "transit_service_port": [
      "value1"
    ],
    "type": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud NAT ListPrivateDnats --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  dnat_rules.[N].id
    string    Specifies the DNAT rule ID.
  dnat_rules.[N].project_id
    string    Specifies the project ID.
  dnat_rules.[N].description
    string    Provides supplementary information about the DNAT rule.
  dnat_rules.[N].transit_ip_id
    string    Specifies the ID of the transit IP address.
  dnat_rules.[N].gateway_id
    string    Specifies the private NAT gateway ID.
  dnat_rules.[N].network_interface_id
    string    Specifies the port ID of the resource that the NAT gateway is bound to. The resource can be a compute instance, load balancer (v2 or v3), or virtual IP address.
  dnat_rules.[N].type
    string    Specifies the backend resource type of the DNAT rule.
    The type can be:
    - COMPUTE: The backend resource is a compute instance.
    - VIP: The backend resource is a virtual IP address.
    - ELB: The backend resource is a v2 load balancer.
    - ELBv3: The backend resource is a v3 load balancer.
    - CUSTOMIZE: The backend resource is a user-defined IP address.
  dnat_rules.[N].protocol
    string    Specifies the protocol type.
    TCP, UDP, and ANY are supported.
    The protocol number of TCP, UDP, and ANY are 6, 17, and 0, respectively.
  dnat_rules.[N].private_ip_address
    string    Specifies the port IP address that the NAT gateway uses. The resource can be a compute instance, load balancer (v2 or v3), or virtual IP address.
  dnat_rules.[N].internal_service_port
    string    Specifies the port number of the resource, which can be a compute instance, load balancer (v2 or v3), or virtual IP address.
  dnat_rules.[N].transit_service_port
    string    Specifies the port number of the transit IP address.
  dnat_rules.[N].enterprise_project_id
    string    Specifies the ID of the enterprise project that is associated with the DNAT rule when the DNAT rule is being created.
  dnat_rules.[N].created_at
    string    Specifies when the DNAT rule was created. It is a UTC time in the yyyy-mm-ddThh:mm:ssZ format.
  dnat_rules.[N].updated_at
    string    Specifies when the DNAT rule was updated. It is a UTC time in the yyyy-mm-ddThh:mm:ssZ format.
  dnat_rules.[N].status
    string    Specifies the DNAT rule status of a private NAT gateway.
    The value can be:
    - ACTIVE: The DNAT rule is running properly.
    - FROZEN: The DNAT rule is frozen.
    - INACTIVE: The DNAT rule is inactive.
  request_id
    string    Specifies the request ID.
  page_info.next_marker
    string    Specifies the ID of the last record in this query, which can be used in the next query.
  page_info.previous_marker
    string    Specifies the ID of the first record in the pagination query result. When page_reverse is set to true, this parameter is used together to query resources on the previous page.
  page_info.current_count
    integer    Specifies the ID of the last record in the pagination query result. It is usually used to query resources on the next page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dnat_rules": [
    {
      "created_at": "2019-04-29T07:10:01",
      "description": "aa",
      "enterprise_project_id": "2759da7b-8015-404c-ae0a-a389007b0e2a",
      "gateway_id": "0adefb29-a6c2-48a5-8637-2be67fa03fec",
      "id": "24dd6bf5-48f2-4915-ad0b-5bb111d39c83",
      "internal_service_port": "0",
      "network_interface_id": "dae9393a-b536-491c-a5a2-72edc1104707",
      "private_ip_address": "192.168.1.72",
      "project_id": "da261828016849188f4dcc2ef94d9da9",
      "protocol": "any",
      "status": "ACTIVE",
      "transit_ip_id": "3faa719d-6d18-4ccb-a5c7-33e65a09663e",
      "transit_service_port": "0",
      "type": "COMPUTE",
      "updated_at": "2019-04-29T07:10:01"
    },
    {
      "created_at": "2019-04-29T07:15:41",
      "description": "aa",
      "enterprise_project_id": "2759da7b-8015-404c-ae0a-a389007b0e2a",
      "gateway_id": "0adefb29-a6c2-48a5-8637-2be67fa03fec",
      "id": "25dcdb21-97de-43cd-b476-31637a47f05d",
      "internal_service_port": "0",
      "network_interface_id": "9e2f0dbb-68b2-4c4b-9298-fa4f13187976",
      "private_ip_address": "192.168.1.99",
      "project_id": "da261828016849188f4dcc2ef94d9da9",
      "protocol": "any",
      "status": "ACTIVE",
      "transit_ip_id": "15abdf29-4a68-474c-9963-79c4e6d495d7",
      "transit_service_port": "0",
      "type": "COMPUTE",
      "updated_at": "2019-04-29T07:15:41"
    }
  ],
  "page_info": {
    "current_count": 2,
    "previous_marker": "14338426-6afe-4019-996b-018008113013"
  },
  "request_id": "a7b00469-5a31-4274-bb10-59167243383e"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
