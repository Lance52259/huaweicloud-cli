# CreateVirtualGateway

This API is used to create a virtual gateway.

- Service: DC (DC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/dcaas/virtual-gateways`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --virtual_gateway.bgp_asn
    optional    integer    body    Specifies the local BGP ASN of the virtual gateway.
  --virtual_gateway.description
    optional    string    body    Provides supplementary information about the virtual gateway.
  --virtual_gateway.enterprise_project_id
    optional    string    body    Specifies the ID of the enterprise project that the virtual gateway belongs to.
  --virtual_gateway.enterprise_router_id
    optional    string    body    Specifies the ID of the enterprise router that the virtual gateway is attached to. This parameter is mandatory when a virtual gateway is attached to an enterprise router.
  --virtual_gateway.local_ep_group.[N]
    optional    array<string>    body    Lists the IPv4 subnets that can be accessed over the virtual gateway. Generally, the list contains the subnet CIDR blocks of the associated VPC. [This parameter is mandatory when a virtual gateway is used by a connection for accessing a VPC.](tag:dt)
  --virtual_gateway.local_ep_group_ipv6.[N]
    optional    array<string>    body    Specifies the IPv6 subnets connected by the virtual gateway, which is usually the CIDR blocks of a VPC. This is a reserved field.
  --virtual_gateway.name
    optional    string    body    Specifies the virtual gateway name.
  --virtual_gateway.tags.[N].key
    optional    string    body    Specifies the tag key. Each key cannot start or end with a space, or start with _sys_. Only letters, digits, spaces, and the following special characters are allowed: _.:=+-@
  --virtual_gateway.tags.[N].value
    optional    string    body    Specifies the tag value. The value can contain letters, digits, spaces, and the following special characters: _.:/=+-@
  --virtual_gateway.vpc_id
    optional    string    body    Specifies the ID of the VPC that the virtual gateway is associated with. [This parameter is mandatory when a virtual gateway is used by a connection for accessing a VPC.](tag:dt)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC CreateVirtualGateway --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC CreateVirtualGateway --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "virtual_gateway": {
      "bgp_asn": 65000,
      "description": "string",
      "enterprise_project_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "enterprise_router_id": "61fa53c9-4446-4ebd-89b9-11a52b653a9c",
      "local_ep_group": [
        {}
      ],
      "local_ep_group_ipv6": [
        {}
      ],
      "name": "vgw-001",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ],
      "vpc_id": "d920d76d-a0b7-4453-a39e-22ff55475348"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC CreateVirtualGateway --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  virtual_gateway.id
    string    Specifies the virtual gateway ID.
  virtual_gateway.vpc_id
    string    Specifies the ID of the VPC connected by the virtual gateway.
  virtual_gateway.enterprise_router_id
    string    Specifies the ID of the enterprise router that the virtual gateway is attached to.
  virtual_gateway.tenant_id
    string    Specifies the ID of the project that the instance belongs to.
  virtual_gateway.name
    string    Specifies the virtual gateway name.
  virtual_gateway.description
    string    Provides supplementary information about the virtual gateway.
  virtual_gateway.type
    string    Specifies the virtual gateway type. The value can only be **default**.
  virtual_gateway.local_ep_group.[N]
    array<string>    Specifies the IPv4 subnets connected by the virtual gateway, which is usually the CIDR blocks of a VPC.
  virtual_gateway.local_ep_group_ipv6.[N]
    array<string>    Specifies the IPv6 subnets connected by the virtual gateway, which is usually the CIDR blocks of a VPC. This is a reserved field.
  virtual_gateway.admin_state_up
    boolean    Specifies the administrative status, which can be **true** or **false**.
  virtual_gateway.status
    string    Specifies the virtual gateway status, which can be **ACTIVE**, **DOWN**, **BUILD**, **ERROR**, **PENDING_CREATE**, **PENDING_UPDATE**, or **PENDING_DELETE**.
  virtual_gateway.bgp_asn
    integer    Specifies the local BGP ASN of the virtual gateway.
  virtual_gateway.enterprise_project_id
    string    Specifies the ID of the enterprise project that the virtual gateway belongs to.
  virtual_gateway.device_id
    string    Specifies the ID of the device that the virtual interface belongs to.
  virtual_gateway.redundant_device_id
    string    Specifies the ID of the redundant device.
  virtual_gateway.public_border_group
    string    Specifies the public border group of the AZ, indicating whether the site is a HomeZones site.
  virtual_gateway.tags.[N].key
    string    Specifies the tag key. Each key cannot start or end with a space, or start with _sys_. Only letters, digits, spaces, and the following special characters are allowed: _.:=+-@
  virtual_gateway.tags.[N].value
    string    Specifies the tag value. The value can contain letters, digits, spaces, and the following special characters: _.:/=+-@
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "request_id": "string",
  "virtual_gateway": {
    "admin_state_up": true,
    "bgp_asn": 64513,
    "description": "My virtualGateway for prod",
    "device_id": "string",
    "enterprise_project_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "enterprise_router_id": "61fa53c9-4446-4ebd-89b9-11a52b653a9c",
    "id": "string",
    "local_ep_group": [
      "192.168.1.0/24"
    ],
    "local_ep_group_ipv6": [
      "string"
    ],
    "name": "vgw-192",
    "public_border_group": "string",
    "redundant_device_id": "string",
    "status": "ACTIVE",
    "tags": [
      {
        "key": "key",
        "value": "value"
      }
    ],
    "tenant_id": "32f7402e18154ce5861c9989df956394",
    "type": "default",
    "vpc_id": "2987769e-5e71-4e23-b69f-6fa1af39dc00"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
