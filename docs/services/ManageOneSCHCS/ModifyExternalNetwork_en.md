# ModifyExternalNetwork

Modify an external network.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/orchestration/v3.0/fcvpc/external-networks/{{network_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --network_id
    required    string    path    Indicates the external network ID.
  --cloud_infra_id
    required    string    body    Indicates a cloud resource pool ID.
  --name
    required    string    body    Indicates a Network Name.
  --description
    optional    string    body    Indicates the network description.
  --ip_bcst_suppress
    optional    integer    body    Set broadcast throttling bandwidth, the default value is 0, which means that the broadcast suppression bandwidth is not set, in the case of a range of [1,5000]pps.
    This parameter is optional.
    SRIOV DVS is not supported.
  --ipv4_primary_dns
    optional    string    body    Indicates the IPv4 address of the preferred DNS server.
  --ipv4_second_dns
    optional    string    body    Indicates the IPv4 address of the alternate DNS server.
  --ipv4_subnet.allocation_pools.[N].end
    optional    string    body    Indicates the end IP address.
  --ipv4_subnet.allocation_pools.[N].start
    optional    string    body    Indicates the start IP address.
  --ipv6_primary_dns
    optional    string    body    Indicates the IPv6 address of the preferred DNS server.
  --ipv6_second_dns
    optional    string    body    Indicates the IPv6 address of the alternate DNS server.
  --ipv6_subnet.allocation_pools.[N].end
    optional    string    body    Indicates the end IP address.
  --ipv6_subnet.allocation_pools.[N].start
    optional    string    body    Indicates the start IP address.
  --is_calc_tcp_check_sum
    optional    boolean    body    Whether to enable calculate the TCP checksuming values:
      true: Calculate the TCP checksuming.
      false: Disable calculate the TCP checksuming. (Default value)
    This parameter is optional.
    SRIOV and EVS DVS is not supported.
  --is_dhcp_isolation
    optional    boolean    body    Whether to enable the DHCP isolation values:
      true: Enable the DHCP isolation.
      false: Disable the DHCP isolation. (Default value)
    This parameter is optional.
    SRIOV DVS is not supported.
  --is_ip_mac_bind
    optional    boolean    body    Whether to enable the binding between IP and MAC addresses
    Values:
      true: Enable the binding between IP and MAC addresses.
      false: Disable the binding between IP and MAC addresses. (Default value)
    This parameter is optional.
  --priority
    optional    integer    body    Priority of the port group
    The value is an integer ranging from 2 to 7. A smaller value indicates a higher priority, and a port group with a higher priority has precedence in using network bandwidth resource.
    Default value: 7
    This parameter is valid only after txLimit is set.
  --rx_burst_size
    optional    integer    body    Burst receive size
    Value range: 1 to 10000 Mbit/s
    This parameter is optional.
    This parameter is valid only after rxLimit is set.
    The default value is the rxPeakLimit value.
    For example, if the Peak send rate is set to 100 Mbit/s, the default burst send size is 100 Mbit/s.
  --rx_limit
    optional    integer    body    Average receive rate (in Mbit/s). The value is an integer ranging from 1 to the maximum NIC rate (10 x 1000).
    This parameter is optional.
  --rx_peak_limit
    optional    integer    body    Peak receive rate (Mbit/s). The value is an integer ranging from the rxLimit value to the maximum NIC rate (10 x 1000).
    This parameter is optional.
    This parameter is valid only after rxLimit is set.
    The default value is the rxLimit value.
  --tx_burst_size
    optional    integer    body    Burst send size
    Value range: 1 to 10000 Mbit/s
    This parameter is optional.
    This parameter is valid only after txLimit is set.
    The default value is the txPeakLimit value.
    For example, if the Peak send rate is set to 100 Mbit/s, the default burst send size is 100 Mbit/s.
  --tx_limit
    optional    integer    body    Average bandwidth of the port group. The value is an integer ranging from 1 to the maximum NIC rate (10 x 1000).
    This parameter is mandatory when the priority parameter is specified.
  --tx_peak_limit
    optional    integer    body    Peak send rate (Mbit/s). The value is an integer ranging from the txLimit value to the maximum NIC rate (10 x 1000).
    This parameter is optional.
    This parameter is valid only after txLimit is set.
    The default value is the txLimit value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ModifyExternalNetwork --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ModifyExternalNetwork --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cloud_infra_id": "value",
    "description": "value",
    "ip_bcst_suppress": 1,
    "ipv4_primary_dns": "value",
    "ipv4_second_dns": "value",
    "ipv4_subnet": {
      "allocation_pools": [
        {
          "end": "value",
          "start": "value"
        }
      ]
    },
    "ipv6_primary_dns": "value",
    "ipv6_second_dns": "value",
    "ipv6_subnet": {
      "allocation_pools": [
        {
          "end": "value",
          "start": "value"
        }
      ]
    },
    "is_calc_tcp_check_sum": true,
    "is_dhcp_isolation": true,
    "is_ip_mac_bind": true,
    "name": "value",
    "priority": 1,
    "rx_burst_size": 1,
    "rx_limit": 1,
    "rx_peak_limit": 1,
    "tx_burst_size": 1,
    "tx_limit": 1,
    "tx_peak_limit": 1
  },
  "path": {
    "network_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ModifyExternalNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "network_id": "30000000223",
  "task_id": "5e36b994-fa91-4ae8-b177-483074c04b35"
}
```

## Common Error Codes

No built-in error code data for this service.
