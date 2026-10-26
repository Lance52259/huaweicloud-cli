# ListNatGateways

This API is used to query public NAT gateways.

- Service: NAT (NAT)
- API Version: v2
- Request: `GET /v2/{{project_id}}/nat_gateways`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --admin_state_up
    optional    boolean    query    Specifies whether the instance is unfrozen or frozen.
    The value can be:
    - true: unfrozen.
    - false: frozen.
  --created_at
    optional    string    query    Specifies when the public NAT gateway was created. It is a UTC time in yyyy-mm-ddThh:mm:ssZ format.
  --description
    optional    string    query    Provides supplementary information about the public NAT gateway. The description can contain a maximum of 255 characters.
  --enterprise_project_id
    optional    string    query    Specifies the ID of the enterprise project associated with the public NAT gateway when the NAT gateway is created.
  --id
    optional    string    query    Specifies the ID of the public NAT gateway.
  --internal_network_id
    optional    string    query    Specifies the network ID of the downstream interface (the next hop of DVR) of the public NAT gateway. DVR is Distributed Virtual Routing.
  --limit
    optional    integer    query    Specifies the number of records displayed on each page.
    Value range: 1 to 2000
    Default value: 2000
  --marker
    optional    string    query    Specifies the ID of the resource from which a pagination query starts, indicating that the query starts from the next record of the specified resource.
    - If parameters marker and limit are not specified, all resource records (2,000 by default) on the first page will be returned.
    - If marker is not specified and limit is set to 10, the first to tenth resource records will be returned.
    - If marker is set to the resource ID of the tenth record and limit is set to 10, the 11th to 20th resource records will be returned.
    - If marker is set to the resource ID of the tenth record and limit is not specified, the eleventh and subsequent resource records (2,000 by default) will be returned.
  --name
    optional    string    query    Specifies the name of the public NAT gateway. The name can contain a maximum of 64 characters.
    Only digits, letters, underscores (_), and hyphens (-) are allowed.
  --router_id
    optional    string    query    Specifies the VPC ID.
  --sort_dir
    optional    string    query    Specifies the sorting order of returned results, which can be asc (ascending order) or desc (descending order).
  --sort_key
    optional    string    query    Specifies the key used during sorting.
  --spec
    optional    array<string>    query    Specifies the public NAT gateway specifications.
    The options are as follows:
    - 1: small, which supports a maximum of 10,000 SNAT connections
    - 2: medium, which supports a maximum of 50,000 SNAT connections
    - 3: large, which supports a maximum of 200,000 SNAT connections
    - 4: extra-large, which supports a maximum of 1,000,000 SNAT connections
    - 5: enterprise-class, which supports up to 10,000,000 SNAT connections.
  --status
    optional    array<string>    query    Specifies the status of the public NAT gateway. 
    The value can be: 
    - ACTIVE: The public NAT gateway is available. 
    - PENDING_CREATE: The public NAT gateway is being created. 
    - PENDING_UPDATE: The public NAT gateway is being updated. 
    - PENDING_DELETE: The public NAT gateway is being deleted. 
    - INACTIVE: The public NAT gateway is unavailable.
  --tenant_id
    optional    string    query    Specifies the project ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud NAT ListNatGateways --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud NAT ListNatGateways --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "admin_state_up": true,
    "created_at": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "id": "value",
    "internal_network_id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "router_id": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "spec": [
      "value1"
    ],
    "status": [
      "value1"
    ],
    "tenant_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud NAT ListNatGateways --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  nat_gateways.[N].id
    string    Specifies the ID of the public NAT gateway.
  nat_gateways.[N].tenant_id
    string    Specifies the project ID.
  nat_gateways.[N].name
    string    Specifies the name of a public NAT gateway. The name can contain a maximum of 64 characters.
  nat_gateways.[N].description
    string    Provides supplementary information about the public NAT gateway. The description can contain a maximum of 255 characters.
  nat_gateways.[N].spec
    string    Specifies the public NAT gateway specifications.
    The options are as follows:
    - 1: small, which supports a maximum of 10,000 SNAT connections
    - 2: medium, which supports a maximum of 50,000 SNAT connections
    - 3: large, which supports a maximum of 200,000 SNAT connections
    - 4: extra-large, which supports a maximum of 1,000,000 SNAT connections
    - 5: enterprise-class, which supports up to 10,000,000 SNAT connections.
  nat_gateways.[N].status
    string    Specifies the status of the public NAT gateway. 
    The value can be: 
    - ACTIVE: The public NAT gateway is available. 
    - PENDING_CREATE: The public NAT gateway is being created. 
    - PENDING_UPDATE: The public NAT gateway is being updated. 
    - PENDING_DELETE: The public NAT gateway is being deleted. 
    - INACTIVE: The public NAT gateway is unavailable.
  nat_gateways.[N].admin_state_up
    boolean    Specifies whether the instance is unfrozen or frozen.
    The value can be:
    - true: unfrozen.
    - false: frozen.
  nat_gateways.[N].created_at
    string    Specifies the time when the public NAT gateway is created, format yyyy-mm-ddThh:mm:ssZ.
  nat_gateways.[N].router_id
    string    Specifies the VPC ID.
  nat_gateways.[N].internal_network_id
    string    Specifies the network ID of the downstream interface (the next hop of DVR) of the public NAT gateway.
  nat_gateways.[N].enterprise_project_id
    string    Specifies
    the ID of the enterprise project associated with the public NAT gateway when the NAT gateway is created.
  nat_gateways.[N].session_conf.tcp_session_expire_time
    integer    Specifies the TCP session duration length.
  nat_gateways.[N].session_conf.udp_session_expire_time
    integer    Specifies the UDP session duration length.
  nat_gateways.[N].session_conf.icmp_session_expire_time
    integer    Specifies the ICMP session duration length.
  nat_gateways.[N].session_conf.tcp_time_wait_time
    integer    Specifies how long the side that actively closed the TCP connection is in the TIME_WAIT state.
  nat_gateways.[N].ngport_ip_address
    string    Specifies the private IP address of the public NAT gateway, which is allocated by the subnet in the VPC.
  nat_gateways.[N].billing_info
    string    Order information. This parameter is available only when a period resource is subscribed. This parameter is left blank when a on demand resource is subscribed.
  nat_gateways.[N].dnat_rules_limit
    integer    Maximum number of DNAT rules under the public NAT gateway. The default value is 200.
  nat_gateways.[N].snat_rule_public_ip_limit
    integer    Maximum number of EIPs in the EIP pool of the SNAT rule under the public NAT gateway. The default value is 20.
  nat_gateways.[N].pps_max
    integer    Specifies the maximum number of data packets that can be received or sent by a NAT gateway per second, indicating its traffic handling capacity.
  nat_gateways.[N].bps_max
    integer    Specifies the maximum amount of data that can be transmitted over the public NAT gateway per second. Unit: Mbit/s
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "nat_gateways": [
    {
      "admin_state_up": true,
      "billing_info": "",
      "created_at": "2017-11-15 14:50:39.505112",
      "description": "nat01",
      "dnat_rules_limit": 200,
      "enterprise_project_id": "0aad99bc-f5f6-4f78-8404-c598d76b0ed2",
      "id": "a253be25-ae7c-4013-978b-3c0785eccd63",
      "internal_network_id": "5930796a-6026-4d8b-8790-6c6bfc9f87e8",
      "name": "wj3",
      "ngport_ip_address": "192.168.0.138",
      "router_id": "b1d81744-5165-48b8-916e-e56626feb88f",
      "session_conf": {
        "icmp_session_expire_time": 10,
        "tcp_session_expire_time": 900,
        "tcp_time_wait_time": 5,
        "udp_session_expire_time": 300
      },
      "snat_rule_public_ip_limit": 20,
      "spec": "2",
      "status": "ACTIVE",
      "tenant_id": "27e25061336f4af590faeabeb7fcd9a3"
    },
    {
      "admin_state_up": true,
      "billing_info": "",
      "created_at": "2017-11-17 07:41:07.538062",
      "description": "1234",
      "dnat_rules_limit": 200,
      "enterprise_project_id": "0",
      "id": "e824f1b4-4290-4ebc-8322-cfff370dbd1e",
      "internal_network_id": "fc09463b-4ef8-4c7a-93c8-92d9ca6daf9d",
      "name": "lyl001",
      "ngport_ip_address": "192.168.5.210",
      "router_id": "305dc52f-13dd-429b-a2d4-444a1039ba0b",
      "session_conf": {
        "icmp_session_expire_time": 10,
        "tcp_session_expire_time": 900,
        "tcp_time_wait_time": 5,
        "udp_session_expire_time": 300
      },
      "snat_rule_public_ip_limit": 20,
      "spec": "2",
      "status": "ACTIVE",
      "tenant_id": "27e25061336f4af590faeabeb7fcd9a3"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
