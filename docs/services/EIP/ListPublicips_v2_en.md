# ListPublicips

Query EIPs.

- Service: EIP (EIP)
- API Version: v2
- Request: `GET /v1/{{project_id}}/publicips`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --allow_share_bandwidth_type_any
    optional    array<string>    query    Shared bandwidth type. EIPs can be filtered based on shared bandwidth types.
    You can specify multiple shared bandwidth types, which are separated by commas (,).
  --enterprise_project_id
    optional    string    query    Enterprise project ID. This parameter can be used to filter EIPs of an enterprise project.
     The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-). Value 0 indicates the default enterprise project. To obtain the EIPs bound to all enterprise projects of the user, set this parameter to all_granted_eps.
  --id
    optional    array<string>    query    ID of the EIP, which uniquely identifies the EIP
  --ip_version
    optional    integer    query    IP address version
     4: IPv4
     6: IPv6
  --limit
    optional    integer    query    The number of records displayed on each page
     The value ranges from 0 to intmax.
  --marker
    optional    string    query    The value is the ID of the last record on the previous page. If this parameter is left blank, the first page is queried.
  --port_id
    optional    array<string>    query    Port ID of the EIP
  --private_ip_address
    optional    array<string>    query    Private IP address of the associated port
  --public_ip_address
    optional    array<string>    query    The obtained EIP if only IPv4 EIPs are available, or the IPv4 EIP corresponding to the IPv6 EIP if IPv6 EIPs are available
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP ListPublicips/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP ListPublicips/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "allow_share_bandwidth_type_any": [
      "value1"
    ],
    "enterprise_project_id": "value",
    "id": [
      "value1"
    ],
    "ip_version": 1,
    "limit": 1,
    "marker": "value",
    "port_id": [
      "value1"
    ],
    "private_ip_address": [
      "value1"
    ],
    "public_ip_address": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EIP ListPublicips/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  publicips.[N].bandwidth_id
    string    Bandwidth ID of an EIP
  publicips.[N].bandwidth_name
    string    Bandwidth name
  publicips.[N].bandwidth_share_type
    string    Whether it is a shared bandwidth or dedicated bandwidth.
     The value can be PER or WHOLE.
     WHOLE: Shared bandwidth
     PER: Dedicated bandwidth
     IPv6 addresses do not support bandwidth whose type is WHOLE.
  publicips.[N].bandwidth_size
    integer    Bandwidth size in Mbit/s
  publicips.[N].create_time
    string    Time (UTC) when the EIP was assigned.
  publicips.[N].enterprise_project_id
    string    Enterprise project ID The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-).
     When you assign an EIP, associate an enterprise project ID with the EIP.
  publicips.[N].id
    string    ID of the EIP, which uniquely identifies the EIP
  publicips.[N].port_id
    string    Port ID
     The parameter is returned only when an EIP is bound.
  publicips.[N].private_ip_address
    string    Private IP address bound to the EIP
     The parameter is returned only when an EIP is bound.
  publicips.[N].profile.order_id
    string    Order ID
  publicips.[N].profile.product_id
    string    Product ID
  publicips.[N].profile.region_id
    string    Region ID
  publicips.[N].profile.user_id
    string    User ID
  publicips.[N].public_ip_address
    string    The obtained EIP if only IPv4 EIPs are available, or the IPv4 EIP corresponding to the IPv6 EIP if IPv6 EIPs are available
  publicips.[N].tags.[N]
    array<string>    The user label is not displayed by default.
  publicips.[N].status
    string    EIP status
     The value can be FREEZED, BIND_ERROR, BINDING, PENDING_DELETE, PENDING_CREATE, NOTIFYING, NOTIFY_DELETE, PENDING_UPDATE, DOWN (the EIP is in the unbound status), ACTIVE (the EIP is in the bound status), ELB (the EIP is bound to a load balancer), VPN (the EIP is bound to a VPN), or ERROR (an exception occurs).
  publicips.[N].tenant_id
    string    Project ID
  publicips.[N].type
    string    EIP type
  publicips.[N].public_ipv6_address
    string    Obtained EIP if IPv6 EIPs are available. This parameter does not exist if only IPv4 EIPs are available.
  publicips.[N].ip_version
    integer    IP address version. The value can be 4 or 6.
     4: IPv4
     6: IPv6
  publicips.[N].public_border_group
    string    Whether the resource is in a central region or an edge site
    The value can be center or an edge site name
    Only EIPs that are in the same region or site as a shared bandwidth can be added to the bandwidth.
  publicips.[N].allow_share_bandwidth_types.[N]
    array<string>    The types of the shared bandwidth to which the EIP can be added.
              If the list is empty, the EIP cannot be added to any shared bandwidth.
    The EIP can be added only to the shared bandwidth of these types.
  publicips.[N].alias
    string    EIP name
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "publicips": [
    {
      "allow_share_bandwidth_types": [
        "share"
      ],
      "bandwidth_id": "3fa5b383-5a73-4dcb-a314-c6128546d855",
      "bandwidth_name": "bandwidth-test",
      "bandwidth_share_type": "PER",
      "bandwidth_size": 5,
      "create_time": "2015-07-16 04:22:32",
      "enterprise_project_id": "b261ac1f-2489-4bc7-b31b-c33c3346a439",
      "id": "6285e7be-fd9f-497c-bc2d-dd0bdea6efe0",
      "ip_version": 4,
      "port_id": "4977b983-cd4f-4ecc-93a1-cb52d848a9b3",
      "private_ip_address": "192.168.10.5",
      "profile": {
        "order_id": "xxxxxxxxx",
        "product_id": "00301-48027-0--0",
        "region_id": "xxx",
        "user_id": "35f2b308f5d64441a6fa7999fbcd4321"
      },
      "public_border_group": "center",
      "public_ip_address": "161.xx.xx.9",
      "status": "ACTIVE",
      "tenant_id": "8b7e35ad379141fc9df3e178bd64f55c",
      "type": "5_bgp"
    },
    {
      "allow_share_bandwidth_types": [
        "share"
      ],
      "bandwidth_id": "a79fd11a-047b-4f5b-8f12-99c178cc780a",
      "bandwidth_name": "bandwidth-test1",
      "bandwidth_share_type": "PER",
      "bandwidth_size": 5,
      "create_time": "2015-07-16 04:23:03",
      "enterprise_project_id": "0",
      "id": "80d5b82e-43b9-4f82-809a-37bec5793bd4",
      "ip_version": 4,
      "profile": {},
      "public_border_group": "center",
      "public_ip_address": "161.xx.xx.10",
      "status": "DOWN",
      "tenant_id": "8b7e35ad379141fc9df3e178bd64f55c",
      "type": "5_bgp"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
