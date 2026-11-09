# CreateSharedBandwidth

Assign a shared bandwidth.

- Service: EIP (EIP)
- API Version: v2
- Request: `POST /v2.0/{{project_id}}/bandwidths`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --bandwidth.name
    required    string    body    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
     Bandwidth name
  --bandwidth.size
    required    integer    body    Bandwidth size. The shared bandwidth has a minimum limit, which may vary depending on the sites. The default minimum value is 5 Mbit/s.
     The value ranges from 5 Mbit/s to 2000 Mbit/s by default. (The specific range may vary depending on the configuration in each region. You can see the available bandwidth range on the management console.)
     If a decimal fraction (for example 10.2) or a character string (for example "10") is specified, the specified value will be automatically converted to an integer.
     The minimum increment for bandwidth adjustment varies depending on the bandwidth range. The details are as follows:
     The minimum increment is 1 Mbit/s if the allowed bandwidth ranges from 0 Mbit/s to 300 Mbit/s (with 300 Mbit/s included).
     The minimum increment is 50 Mbit/s if the allowed bandwidth ranges from 300 Mbit/s to 1,000 Mbit/s.
     The minimum increment is 500 Mbit/s if the allowed bandwidth is greater than 1,000 Mbit/s.
  --bandwidth.bandwidth_type
    optional    string    body    Bandwidth type. The default value is share for the central site and edgeshare for the edge site.
    Value range: bandwidth types available to the current tenant
  --bandwidth.charge_mode
    optional    string    body    Whether the billing is based on bandwidth or 95th percentile bandwidth (enhanced).
     The value can be bandwidth or 95peak_plus (billed by enhanced 95th percentile bandwidth). If the value is an empty character string or no value is specified, the value bandwidth is used.
     Only shared bandwidths supports 95peak_plus (enhanced 95th percentile bandwidth). If you choose to be billed by 95th percentile bandwidth (enhanced), you need to specify the guaranteed bandwidth percentage. The default value is 20%.
  --bandwidth.enterprise_project_id
    optional    string    body    Enterprise project ID The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-).
     When assigning a shared bandwidth, associate the enterprise project ID with the shared bandwidth
  --bandwidth.public_border_group
    optional    string    body    Whether the resource is in a central region or an edge site
    The value can be center or an edge site name
    Only EIPs that are in the same region or site as a shared bandwidth can be added to the bandwidth.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP CreateSharedBandwidth/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP CreateSharedBandwidth/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bandwidth": {
      "bandwidth_type": "string",
      "charge_mode": "bandwidth",
      "enterprise_project_id": "string",
      "name": "string",
      "public_border_group": "string",
      "size": 0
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
hcloud EIP CreateSharedBandwidth/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  bandwidth.billing_info
    string    Billing information
     If billinginfo is specified, the bandwidth is in yearly/monthly billing mode.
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
    boolean    Whether to enable QoS for shared bandwidths. (This field is available only in Shanghai 1.)
  bandwidth.rule_quota
    integer    Maximum number of grouping rules supported by the bandwidth. (This field is available only in Shanghai 1.)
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
  bandwidth.created_at
    string    Time (UTC) when the resource is created.
     Format: yyyy-MM-ddTHH:mm:ss
  bandwidth.updated_at
    string    Time (UTC) when the resource is updated.
     Format: yyyy-MM-ddTHH:mm:ss
  bandwidth.public_border_group
    string    Whether the resource is in a central region or an edge site
    The value can be center or an edge site name
    Only EIPs that are in the same region or site as a shared bandwidth can be added to the bandwidth.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bandwidth": {
    "bandwidth_rules": [],
    "bandwidth_type": "share",
    "billing_info": "",
    "charge_mode": "bandwidth",
    "enable_bandwidth_rules": false,
    "enterprise_project_id": "b261ac1f-2489-4bc7-b31b-c33c3346a439",
    "id": "3fa5b383-5a73-4dcb-a314-c6128546d855",
    "name": "bandwidth123",
    "publicip_info": [],
    "rule_quota": 0,
    "share_type": "WHOLE",
    "size": 10,
    "status": "NORMAL",
    "tenant_id": "8b7e35ad379141fc9df3e178bd64f55c"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
