# AddPublicipsIntoSharedBandwidth

Add an EIP to a shared bandwidth.

- Service: EIP (EIP)
- API Version: v2
- Request: `POST /v2.0/{{project_id}}/bandwidths/{{bandwidth_id}}/insert`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --bandwidth_id
    required    string    path    Bandwidth ID, which uniquely identifies the bandwidth
  --bandwidth.publicip_info.[N].publicip_id
    required    string    body    ID of the EIP or IPv6 port that uses the bandwidth
  --bandwidth.publicip_info.[N].publicip_type
    optional    string    body    If the publicip_id value is the EIP ID, this parameter will be ignored. If publicip_id is the ID of the IPv6 port, this parameter must be set to 5_dualStack. This only applies to the CN North-Beijing4 region.
```

## Examples

```bash
hcloud EIP AddPublicipsIntoSharedBandwidth/v2 --cli-profile=profileName --project_id=value --bandwidth_id=value --bandwidth.publicip_info.[N].publicip_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  bandwidth.bandwidth_type
    string    Bandwidth type. The default value for the shared bandwidth is share.
     The value can be share, bgp, telcom, or sbgp.
     share: Shared bandwidth
     bgp: Dynamic BGP
     telcom: China Unicom
     sbgp: Static BGP
  bandwidth.charge_mode
    string    Whether the bandwidth is billed by traffic, bandwidth, or 95th percentile bandwidth (enhanced).
     The value can be bandwidth, traffic, or 95peak_plus (billed by enhanced 95th percentile bandwidth). If the value is an empty character string or no value is specified, the value bandwidth is used.
     Only shared bandwidths support 95peak_plus (enhanced 95th percentile bandwidth). If you choose to be billed by 95th percentile bandwidth (enhanced), you need to specify the guaranteed bandwidth percentage. The default value is 20%.
  bandwidth.id
    string    Bandwidth ID, which uniquely identifies the bandwidth.
  bandwidth.name
    string    Bandwidth name
     The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  bandwidth.publicip_info.[N].publicip_address
    string    EIP or IPv6 port address
  bandwidth.publicip_info.[N].publicip_id
    string    ID of the EIP or IPv6 port that uses the bandwidth
  bandwidth.publicip_info.[N].publicip_type
    string    EIP or IPv6 port type
     The value can be 5_telcom, 5_union, 5_bgp (dynamic BGP), 5_sbgp (static BGP), or 5_ipv6.
     CN Northeast-Dalian: 5_telcom and 5_union
     CN South-Guangzhou: 5_bgp and 5_sbgp
     CN East-Shanghai2: 5_bgp and 5_sbgp
     CN North-Beijing1: 5_bgp, 5_sbgp, and 5_ipv6
     AP-Hong Kong: 5_bgp
     AP-Bangkok: 5_bgp
     AP-Singapore: 5_bgp
     AF-Johannesburg: 5_bgp
     CN Southwest-Guiyang1: 5_bgp and 5_sbgp
     CN North-Beijing4: 5_bgp and 5_sbgp
     The configured value must be supported by the system.
  bandwidth.publicip_info.[N].publicipv6_address
    string    Obtained EIP if IPv6 EIPs are available. This parameter does not exist if only IPv4 EIPs are available.
  bandwidth.publicip_info.[N].ip_version
    integer    IP address version
     The value can be:
     4: IPv4
     6: IPv6
  bandwidth.billing_info
    string    Billing information
     If billinginfo is specified, the bandwidth is in yearly/monthly billing mode.
  bandwidth.share_type
    string    Whether the bandwidth is shared or dedicated.
     The value can be WHOLE or PER.
     The value WHOLE indicates the shared bandwidth, and the value PER indicates the dedicated bandwidth.
  bandwidth.size
    integer    Bandwidth size
     The value ranges from 5 Mbit/s to 2000 Mbit/s by default. (The specific range may vary depending on the configuration in each region. You can see the available bandwidth range on the management console.)
  bandwidth.tenant_id
    string    Tenant ID of the user
  bandwidth.enterprise_project_id
    string    Enterprise project ID The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-).
     When assigning a bandwidth, associate the enterprise project ID with the bandwidth
  bandwidth.status
    string    Bandwidth status
     The value can be:
     FREEZED
     NORMAL
  bandwidth.enable_bandwidth_rules
    boolean    Whether to enable enterprise-level QoS.
    Value range: true or false.
  bandwidth.rule_quota
    integer    Maximum number of grouping rules supported by the bandwidth.
  bandwidth.bandwidth_rules.[N].id
    string    Bandwidth rule ID
  bandwidth.bandwidth_rules.[N].name
    string    Bandwidth rule name
  bandwidth.bandwidth_rules.[N].admin_state_up
    boolean    Configuration status. The value False indicates that the configuration does not take effect.
  bandwidth.bandwidth_rules.[N].egress_size
    integer    Maximum outbound bandwidth in Mbit/s. The value range ranges from 0 to n, where n indicates the shared bandwidth size. If the value is set to 0, the maximum bandwidth, that is the shared bandwidth size will be used.
  bandwidth.bandwidth_rules.[N].egress_guarented_size
    integer    Guaranteed outbound bandwidth in Mbit/s. The value ranges from 0 to x, where x indicates the remaining bandwidth.
  bandwidth.bandwidth_rules.[N].publicip_info.[N].publicip_address
    string    EIP or IPv6 port address
  bandwidth.bandwidth_rules.[N].publicip_info.[N].publicip_id
    string    ID of the EIP or IPv6 port that uses the bandwidth
  bandwidth.bandwidth_rules.[N].publicip_info.[N].publicip_type
    string    EIP or IPv6 port type
     The value can be 5_telcom, 5_union, 5_bgp (dynamic BGP), 5_sbgp (static BGP), or 5_ipv6.
     CN Northeast-Dalian: 5_telcom and 5_union
     CN South-Guangzhou: 5_bgp and 5_sbgp
     CN East-Shanghai2: 5_bgp and 5_sbgp
     CN North-Beijing1: 5_bgp, 5_sbgp, and 5_ipv6
     AP-Hong Kong: 5_bgp
     AP-Bangkok: 5_bgp
     AP-Singapore: 5_bgp
     AF-Johannesburg: 5_bgp
     CN Southwest-Guiyang1: 5_bgp and 5_sbgp
     CN North-Beijing4: 5_bgp and 5_sbgp
     The configured value must be supported by the system.
  bandwidth.bandwidth_rules.[N].publicip_info.[N].publicipv6_address
    string    Obtained EIP if IPv6 EIPs are available. This parameter does not exist if only IPv4 EIPs are available.
  bandwidth.bandwidth_rules.[N].publicip_info.[N].ip_version
    integer    IP address version
     The value can be:
     4: IPv4
     6: IPv6
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bandwidth": {
    "bandwidth_rules": [],
    "bandwidth_type": "share",
    "billing_info": "CS1712121146TSQOJ:0616e2a5dc9f4985ba52ea8c0c7e273c:southchina:35f2b308f5d64441a6fa7999fbcd4321",
    "charge_mode": "bandwidth",
    "enable_bandwidth_rules": false,
    "id": "3fa5b383-5a73-4dcb-a314-c6128546d855",
    "name": "bandwidth123",
    "publicip_info": [
      {
        "ip_version": 4,
        "publicip_address": "::ffff:192.168.89.9",
        "publicip_id": "d91b0028-6f6b-4478-808a-297b75b6812a",
        "publicip_type": "5_dualStack"
      },
      {
        "ip_version": 4,
        "publicip_address": "99.xx.xx.82",
        "publicip_id": "1d184b2c-4ec9-49b5-a3f9-27600a76ba3f",
        "publicip_type": "5_bgp"
      }
    ],
    "rule_quota": 0,
    "share_type": "WHOLE",
    "size": 10,
    "tenant_id": "8b7e35ad379141fc9df3e178bd64f55c"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
