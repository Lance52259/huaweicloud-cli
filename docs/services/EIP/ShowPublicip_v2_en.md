# ShowPublicip

Query a specified EIP.

- Service: EIP (EIP)
- API Version: v2
- Request: `GET /v1/{{project_id}}/publicips/{{publicip_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --publicip_id
    required    string    path    ID of the EIP, which uniquely identifies the EIP
```

## Examples

```bash
hcloud EIP ShowPublicip/v2 --cli-profile=profileName --project_id=value --publicip_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  publicip.tags.[N]
    array<string>    The user label is not displayed by default.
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
  publicip.public_border_group
    string    Whether the resource is in a central region or an edge site
    The value can be center or an edge site name
    Only EIPs that are in the same region or site as a shared bandwidth can be added to the bandwidth.
  publicip.allow_share_bandwidth_types.[N]
    array<string>    The types of the shared bandwidth to which the EIP can be added.
              If the list is empty, the EIP cannot be added to any shared bandwidth.
    The EIP can be added only to the shared bandwidth of these types.
  publicip.alias
    string    EIP name
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "publicip": {
    "allow_share_bandwidth_types": [
      "share"
    ],
    "bandwidth_id": "49c8825b-bed9-46ff-9416-704b96d876a2",
    "bandwidth_name": "bandwidth-test",
    "bandwidth_share_type": "PER",
    "bandwidth_size": 10,
    "create_time": "2015-07-16 04:32:50",
    "enterprise_project_id": "b261ac1f-2489-4bc7-b31b-c33c3346a439",
    "id": "2ec9b78d-9368-46f3-8f29-d1a95622a568",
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
    "public_ip_address": "161.xx.xx.12",
    "status": "ACTIVE",
    "tenant_id": "8b7e35ad379141fc9df3e178bd64f55c",
    "type": "5_bgp"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
