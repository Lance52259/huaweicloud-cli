# UpdatePublicip

Update an EIP, for example, binding an EIP to a NIC, unbinding an EIP from a NIC, or converting the IP address version.

- Service: EIP (EIP)
- API Version: v2
- Request: `PUT /v1/{{project_id}}/publicips/{{publicip_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --publicip_id
    required    string    path    ID of the EIP, which uniquely identifies the EIP
  --publicip.alias
    optional    string    body    EIP name
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
    Constraints: If both alias and port_id are carried, only alias takes effect.
  --publicip.ip_version
    optional    integer    body    IP version
     The value can be 4 or 6.
     4: IPv4
     6: IPv6
     Constraints: The IP address version must be supported by the system. Either parameter port_id or ip_version can be updated.
  --publicip.port_id
    optional    string    body    Port ID
     Constraints: The value must be an existing port ID. If this parameter is not included or the parameter value is left blank, the EIP is unbound. If the specified port ID does not exist or has already been bound with an EIP, an error message will be displayed.
     Either parameter port_id or ip_version can be updated. If both alias and port_id are carried, only alias takes effect.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP UpdatePublicip/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP UpdatePublicip/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "publicip": {
      "alias": "string",
      "ip_version": 4,
      "port_id": "string"
    }
  },
  "path": {
    "project_id": "value",
    "publicip_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EIP UpdatePublicip/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  publicip.bandwidth_id
    string    Bandwidth ID of an EIP
  publicip.bandwidth_name
    string    Bandwidth name
  publicip.bandwidth_share_type
    string    Whether it is a shared bandwidth or dedicated bandwidth.
     The value can be PER or WHOLE.
     WHOLE: Shared bandwidth
     PER: Dedicated bandwidth
     IPv6 addresses do not support bandwidth whose type is WHOLE.
  publicip.bandwidth_size
    integer    Bandwidth size in Mbit/s
  publicip.create_time
    string    Time (UTC) when the EIP was assigned.
  publicip.enterprise_project_id
    string    Enterprise project ID The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-).
     When you assign an EIP, associate an enterprise project ID with the EIP.
  publicip.id
    string    ID of the EIP, which uniquely identifies the EIP
  publicip.port_id
    string    Port ID
     The parameter is returned only when an EIP is bound.
  publicip.private_ip_address
    string    Private IP address bound to the EIP
     The parameter is returned only when an EIP is bound.
  publicip.profile.order_id
    string    Order ID
  publicip.profile.product_id
    string    Product ID
  publicip.profile.region_id
    string    Region ID
  publicip.profile.user_id
    string    User ID
  publicip.public_ip_address
    string    The obtained EIP if only IPv4 EIPs are available, or the IPv4 EIP corresponding to the IPv6 EIP if IPv6 EIPs are available
  publicip.status
    string    EIP status
     The value can be FREEZED, BIND_ERROR, BINDING, PENDING_DELETE, PENDING_CREATE, NOTIFYING, NOTIFY_DELETE, PENDING_UPDATE, DOWN (the EIP is in the unbound status), ACTIVE (the EIP is in the bound status), ELB (the EIP is bound to a load balancer), VPN (the EIP is bound to a VPN), or ERROR (an exception occurs).
  publicip.tenant_id
    string    Project ID
  publicip.type
    string    EIP type
  publicip.public_ipv6_address
    string    Obtained EIP if IPv6 EIPs are available. This parameter does not exist if only IPv4 EIPs are available.
  publicip.ip_version
    integer    IP address version. The value can be 4 or 6.
     4: IPv4
     6: IPv6
  publicip.alias
    string    EIP name
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "publicip": {
    "bandwidth_size": 6,
    "create_time": "2015-07-16 04:10:52",
    "id": "f588ccfa-8750-4d7c-bf5d-2ede24414706",
    "ip_version": 4,
    "port_id": "f588ccfa-8750-4d7c-bf5d-2ede24414706",
    "public_ip_address": "161.xx.xx.7",
    "status": "PENDING_UPDATE",
    "tenant_id": "8b7e35ad379141fc9df3e178bd64f55c",
    "type": "5_bgp"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
