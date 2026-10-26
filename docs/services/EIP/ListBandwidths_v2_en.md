# ListBandwidths

Query bandwidths.

- Service: EIP (EIP)
- API Version: v2
- Request: `GET /v1/{{project_id}}/bandwidths`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    Enterprise project ID. This field can be used to filter out the VPCs associated with a specified enterprise project.
     The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-). Value 0 indicates the default enterprise project. To obtain the VPCs bound to all enterprise projects of the user, set this parameter to all_granted_eps.
  --limit
    optional    integer    query    The number of records displayed on each page
     The value ranges from 0 to intmax.
  --marker
    optional    string    query    The value is the ID of the last record on the previous page. If this parameter is left blank, the first page is queried.
  --share_type
    optional    string    query    Whether the bandwidth is shared or dedicated.
    The value can be WHOLE or PER.
    The value WHOLE indicates the shared bandwidth, and the value PER indicates the dedicated bandwidth.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP ListBandwidths/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP ListBandwidths/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "marker": "value",
    "share_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EIP ListBandwidths/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  bandwidths.[N].bandwidth_type
    string    Bandwidth type. The default value for the shared bandwidth is share.
     The value can be share, bgp, telcom, or sbgp.
     share: Shared bandwidth
     bgp: Dynamic BGP
     telcom: China Unicom
     sbgp: Static BGP
  bandwidths.[N].billing_info
    string    Billing information
     If billinginfo is specified, the bandwidth is in yearly/monthly billing mode.
  bandwidths.[N].charge_mode
    string    Whether the bandwidth is billed by traffic, bandwidth, or 95th percentile bandwidth (enhanced).
     The value can be bandwidth, traffic, or 95peak_plus (billed by enhanced 95th percentile bandwidth). If the value is an empty character string or no value is specified, the value bandwidth is used.
     Only shared bandwidths support 95peak_plus (enhanced 95th percentile bandwidth). If you choose to be billed by 95th percentile bandwidth (enhanced), you need to specify the guaranteed bandwidth percentage. The default value is 20%.
  bandwidths.[N].id
    string    Bandwidth ID, which uniquely identifies the bandwidth.
  bandwidths.[N].name
    string    Bandwidth name
     The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  bandwidths.[N].publicip_info.[N].publicip_address
    string    EIP or IPv6 port address
  bandwidths.[N].publicip_info.[N].publicip_id
    string    ID of the EIP or IPv6 port that uses the bandwidth
  bandwidths.[N].publicip_info.[N].publicip_type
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
  bandwidths.[N].publicip_info.[N].publicipv6_address
    string    Obtained EIP if IPv6 EIPs are available. This parameter does not exist if only IPv4 EIPs are available.
  bandwidths.[N].publicip_info.[N].ip_version
    integer    IP address version
     The value can be:
     4: IPv4
     6: IPv6
  bandwidths.[N].share_type
    string    Whether the bandwidth is shared or dedicated.
     The value can be WHOLE or PER.
     The value WHOLE indicates the shared bandwidth, and the value PER indicates the dedicated bandwidth.
  bandwidths.[N].size
    integer    Bandwidth size
     The value ranges from 5 Mbit/s to 2000 Mbit/s by default. (The specific range may vary depending on the configuration in each region. You can see the available bandwidth range on the management console.)
  bandwidths.[N].tenant_id
    string    Tenant ID of the user
  bandwidths.[N].enterprise_project_id
    string    Enterprise project ID The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-).
     When assigning a bandwidth, associate the enterprise project ID with the bandwidth
  bandwidths.[N].status
    string    Bandwidth status
     The value can be:
     FREEZED
     NORMAL
  bandwidths.[N].enable_bandwidth_rules
    boolean    Whether to enable QoS for shared bandwidths. (This field is available only in Shanghai 1.)
  bandwidths.[N].rule_quota
    integer    Maximum number of grouping rules supported by the bandwidth. (This field is available only in Shanghai 1.)
  bandwidths.[N].bandwidth_rules.[N].id
    string    Bandwidth rule ID
  bandwidths.[N].bandwidth_rules.[N].name
    string    Bandwidth rule name
  bandwidths.[N].bandwidth_rules.[N].admin_state_up
    boolean    Configuration status. The value False indicates that the configuration does not take effect.
  bandwidths.[N].bandwidth_rules.[N].egress_size
    integer    Maximum outbound bandwidth in Mbit/s. The value range ranges from 0 to n, where n indicates the shared bandwidth size. If the value is set to 0, the maximum bandwidth, that is the shared bandwidth size will be used.
  bandwidths.[N].bandwidth_rules.[N].egress_guarented_size
    integer    Guaranteed outbound bandwidth in Mbit/s. The value ranges from 0 to x, where x indicates the remaining bandwidth.
  bandwidths.[N].bandwidth_rules.[N].publicip_info.[N].publicip_address
    string    EIP or IPv6 port address
  bandwidths.[N].bandwidth_rules.[N].publicip_info.[N].publicip_id
    string    ID of the EIP or IPv6 port that uses the bandwidth
  bandwidths.[N].bandwidth_rules.[N].publicip_info.[N].publicip_type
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
  bandwidths.[N].bandwidth_rules.[N].publicip_info.[N].publicipv6_address
    string    Obtained EIP if IPv6 EIPs are available. This parameter does not exist if only IPv4 EIPs are available.
  bandwidths.[N].bandwidth_rules.[N].publicip_info.[N].ip_version
    integer    IP address version
     The value can be:
     4: IPv4
     6: IPv6
  bandwidths.[N].created_at
    string    Time (UTC) when the resource is created.
     Format: yyyy-MM-ddTHH:mm:ss
  bandwidths.[N].updated_at
    string    Time (UTC) when the resource is updated.
     Format: yyyy-MM-ddTHH:mm:ss
  bandwidths.[N].public_border_group
    string    Whether the resource is in a central region or an edge site
    The value can be center or an edge site name
    Only EIPs that are in the same region or site as a shared bandwidth can be added to the bandwidth.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bandwidths": [
    {
      "bandwidth_rules": [],
      "bandwidth_type": "bgp",
      "billing_info": "CS1712121146TSQOJ:0616e2a5dc9f4985ba52ea8c0c7e273c:southchina:35f2b308f5d64441a6fa7999fbcd4321",
      "charge_mode": "bandwidth",
      "enable_bandwidth_rules": false,
      "enterprise_project_id": "0",
      "id": "a79fd11a-047b-4f5b-8f12-99c178cc780a",
      "name": "ddddd",
      "publicip_info": [
        {
          "ip_version": 4,
          "publicip_address": "161.xx.xx.10",
          "publicip_id": "80d5b82e-43b9-4f82-809a-37bec5793bd4",
          "publicip_type": "5_bgp"
        }
      ],
      "rule_quota": 0,
      "share_type": "PER",
      "size": 5,
      "status": "NORMAL",
      "tenant_id": "8b7e35ad379141fc9df3e178bd64f55c"
    },
    {
      "bandwidth_rules": [],
      "bandwidth_type": "bgp",
      "charge_mode": "bandwidth",
      "enable_bandwidth_rules": false,
      "enterprise_project_id": "0",
      "id": "3fa5b383-5a73-4dcb-a314-c6128546d855",
      "name": "22212",
      "publicip_info": [
        {
          "ip_version": 4,
          "publicip_address": "161.xx.xx.9",
          "publicip_id": "6285e7be-fd9f-497c-bc2d-dd0bdea6efe0",
          "publicip_type": "5_bgp"
        }
      ],
      "rule_quota": 0,
      "share_type": "PER",
      "size": 6,
      "status": "NORMAL",
      "tenant_id": "8b7e35ad379141fc9df3e178bd64f55c"
    },
    {
      "bandwidth_rules": [],
      "bandwidth_type": "bgp",
      "charge_mode": "bandwidth",
      "enable_bandwidth_rules": false,
      "enterprise_project_id": "0",
      "id": "f54e0df7-422d-4ab6-8d65-fd436151479c",
      "name": "2222",
      "publicip_info": [
        {
          "ip_version": 4,
          "publicip_address": "161.xx.xx.13",
          "publicip_id": "4ca21961-8e52-4ff4-b9c5-af2dcc2c7b50",
          "publicip_type": "5_bgp"
        }
      ],
      "rule_quota": 0,
      "share_type": "PER",
      "size": 5,
      "status": "NORMAL",
      "tenant_id": "8b7e35ad379141fc9df3e178bd64f55c"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
