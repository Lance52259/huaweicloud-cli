# ListProjectGeipBindings

Querying the Tenant List of Binding Relationships Between GEIPs and Instances

- Service: EIP (EIP)
- API Version: v3
- Request: `GET /v3/{{project_id}}/geip/bindings`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fields
    optional    array<string>    query    In the form of \"fields=geip_id&fields=geip_ip_address&...\", The following fields are supported: geip_id/geip_ip_address/instance_type/instance_id/vnic/vn_list/public_border_group/gcbandwidth/version/created_at/updated_at/instance_vpc_id
  --gcbandwidth.admin_status
    optional    string    query    Backbone bandwidth status
  --gcbandwidth.dscp
    optional    integer    query    DSCP value corresponding to gold, silver, and copper line quality
  --gcbandwidth.id
    optional    string    query    Backbone bandwidth UUID
  --gcbandwidth.size
    optional    integer    query    Backbone bandwidth
  --gcbandwidth.sla_level
    optional    string    query    Describes the network level, including platinum, gold, silver, and copper in descending order.
  --geip_id
    optional    string    query    GEIP uuid
  --geip_ip_address
    optional    string    query    GEIP IP address
  --instance_id
    optional    string    query    Specifies the ID of the bound instance.
  --instance_type
    optional    string    query    Type of the bound instance
  --instance_vpc_id
    optional    string    query    Specifies the VPC ID of the bound instance.
  --limit
    optional    integer    query    umber of records returned on each page. 0–[2000]. The value 2000 is a site-specific item. The value depends on the site.
  --marker
    optional    string    query    Pagination start point
  --offset
    optional    integer    query    Pagination start point
  --public_border_group
    optional    string    query    Egress position of the GEIP
  --sort_dir
    optional    string    query    Sort Direction
     Value range: asc, desc
  --sort_key
    optional    string    query    Sorting, in the form of "sort_key=geip_id&sort_dir=asc"
     Supported fields: geip_id/version/public_border_group/ geip_ip_address/created_at/updated_at
  --vnic.device_id
    optional    string    query    Indicates the instance ID corresponding to the port of the bound instance.
  --vnic.device_owner
    optional    string    query    Indicates the instance owner corresponding to the port of the bound instance.
  --vnic.device_owner_prefixlike
    optional    string    query    Indicates the prefix of the instance owner corresponding to the bound instance port.
  --vnic.instance_id
    optional    string    query    ndicates the instance ID corresponding to the port of the bound instance.
  --vnic.instance_type
    optional    string    query    Indicates the instance type corresponding to the port of the bound instance.
  --vnic.port_id
    optional    string    query    Indicates the UUID of the port bound to the instance.
  --vnic.private_ip_address
    optional    string    query    Specifies the IP address of the bound instance.
  --vnic.vpc_id
    optional    string    query    Specifies the VPN ID of the bound instance.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP ListProjectGeipBindings/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP ListProjectGeipBindings/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "fields": [
      "value1"
    ],
    "gcbandwidth.admin_status": "value",
    "gcbandwidth.dscp": 1,
    "gcbandwidth.id": "value",
    "gcbandwidth.size": 1,
    "gcbandwidth.sla_level": "value",
    "geip_id": "value",
    "geip_ip_address": "value",
    "instance_id": "value",
    "instance_type": "value",
    "instance_vpc_id": "value",
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "public_border_group": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "vnic.device_id": "value",
    "vnic.device_owner": "value",
    "vnic.device_owner_prefixlike": "value",
    "vnic.instance_id": "value",
    "vnic.instance_type": "value",
    "vnic.port_id": "value",
    "vnic.private_ip_address": "value",
    "vnic.vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EIP ListProjectGeipBindings/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  geip_bindings.[N].geip_id
    string    GEIP uuid
  geip_bindings.[N].geip_ip_address
    string    IP address of the GEIP
  geip_bindings.[N].public_border_group
    string    Central site or edge site, which is displayed by default
  geip_bindings.[N].created_at
    string    Creation time
  geip_bindings.[N].updated_at
    string    Update Time
  geip_bindings.[N].instance_type
    string    Type of the bound instance.
  geip_bindings.[N].instance_id
    string    Specifies the ID of the bound instance.
  geip_bindings.[N].version
        Version number of the GEIP.
  geip_bindings.[N].gcbandwidth.id
    string    Backbone bandwidth UUID
  geip_bindings.[N].gcbandwidth.admin_status
    string    Backbone bandwidth status
  geip_bindings.[N].gcbandwidth.size
    integer    Backbone bandwidth size
  geip_bindings.[N].gcbandwidth.short_id
    string    Short_id of the backbone bandwidth
  geip_bindings.[N].gcbandwidth.sla_level
    string    Describes the network level, including platinum, gold, silver, and copper in descending order.
  geip_bindings.[N].gcbandwidth.dscp
    integer    DSCP value corresponding to gold, silver, and copper line quality
  geip_bindings.[N].vnic.private_ip_address
    string    Specifies the IP address of the instance port.
  geip_bindings.[N].vnic.device_id
    string    Indicates the device ID of the port.
  geip_bindings.[N].vnic.device_owner
    string    port device_owner
  geip_bindings.[N].vnic.vpc_id
    string    port vpc_id
  geip_bindings.[N].vnic.port_id
    string    port uuid
  geip_bindings.[N].vnic.mac
    string    port mac address
  geip_bindings.[N].vnic.vtep
    string    port vtep address
  geip_bindings.[N].vnic.vni
    string    port vni
  geip_bindings.[N].vnic.instance_id
    string    Indicates the instance ID of the port.
  geip_bindings.[N].vnic.instance_type
    string    Indicates the instance type of the port.
  geip_bindings.[N].vnic.port_profile
    string    Indicates the profile of a port.
  geip_bindings.[N].vn_list.[N].id
    string    virtualnexthop uuid
  geip_bindings.[N].vn_list.[N].owner
    string    Owner of virtualnexthop
  geip_bindings.[N].vn_list.[N].location
    string    Identifies the location of the gateway, such as POD, AZ, Region, and Global.
  geip_bindings.[N].vn_list.[N].forward_mode
    string    Specifies the nexthop forwarding mode.
     Value range:'Active-Active' all-active mode,'Active-STANDBY' active/standby mode
  geip_bindings.[N].vn_list.[N].cluster_id
    string    pecifies the information about the cluster to which the gateway belongs. This parameter can be left blank.
     Value: a string of 0 to 36 characters
  geip_bindings.[N].vn_list.[N].hash_mode
    string    Specifies the load balancing policy of nexthops at the bottom layer.
     Value range: '2_TUPLE' 2-tuple, '3_TUPLE' triple, '5_TUPLE' 5-tuple
  geip_bindings.[N].vn_list.[N].type
    string    Specifies the network type of the next hop.
     Value range: VXLAN and VLAN
  geip_bindings.[N].vn_list.[N].vni
    integer    Specifies the network ID, which is used together with type.
     Value range: 0-16777215 when type is set to VXLAN; 0-4095 when type is set to VLAN
  geip_bindings.[N].vn_list.[N].nexthops.[N].ip_address
    string    Specifies the actual IP address of the next hop.
     Constraint: In the nexthop list of the same virtual nexthop, the addresses of different nexthops must be unique.
  geip_bindings.[N].vn_list.[N].nexthops.[N].mode
    string    Specifies the active/standby mode. This parameter is used together with forward_mode of virtualnexthop.
     value range: ACTIVE (active) and STANDBY (standby)
  geip_bindings.[N].vn_list.[N].created_at
    string    Specifies the time when a VirtualNexthop object is created. The value is in UTC format.
  geip_bindings.[N].vn_list.[N].updated_at
    string    Specifies the update time of the VirtualNexthop object. The value is in UTC format.
  request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "geip_bindings": [
    {
      "created_at": "2021-07-07T13:10:19",
      "gcbandwidth": {
        "admin_status": "active",
        "dscp": 0,
        "id": "45866d83-e3eb-4380-b58d-525a47031435",
        "short_id": "45866d83",
        "size": 100,
        "sla_level": "Ag"
      },
      "geip_id": "33866d83-e3eb-4380-b58d-525a47031435",
      "geip_ip_address": "15.12.10.45",
      "instance_id": "c88b8567-bd23-4e75-9257-b3052bd51bc1",
      "instance_type": "PORT",
      "public_border_group": "center",
      "updated_at": "2021-07-07T13:10:19",
      "version": 1637893479433,
      "vn_list": [
        {
          "cluster_id": "br-iaas-odin1b",
          "created_at": "2021-07-15T09:44:40Z",
          "forward_mode": "ACTIVE-STANDBY",
          "hash_mode": "5_TUPLE",
          "id": "7cc3ccb1-877f-46bf-9225-ce1df80288cf",
          "location": "br-iaas-odin1b",
          "nexthops": [
            {
              "ip_address": "18.9.203.100",
              "mode": "ACTIVE"
            }
          ],
          "owner": "br2gw",
          "type": "VXLAN",
          "updated_at": "2021-07-15T09:44:40Z",
          "vni": 4000
        }
      ],
      "vnic": {
        "device_id": "aa4c1bb3-7a61-4f1b-a828-bd41b742d4f4",
        "device_owner": "compute:br-iaas-odin1a",
        "instance_id": "",
        "instance_type": "",
        "mac": "fa:16:3e:25:db:02",
        "port_id": "b52eec78-271d-48fa-a6df-fc9761416f56",
        "port_profile": null,
        "private_ip_address": "172.16.1.49",
        "vni": null,
        "vpc_id": "4ec81e96-7d45-488b-833f-792c8f1e679a",
        "vtep": null
      }
    }
  ],
  "request_id": "6d81f3f0-1c4a-4fba-aaca-1b9e762125d4"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
