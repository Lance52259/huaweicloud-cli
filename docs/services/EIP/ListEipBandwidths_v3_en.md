# ListEipBandwidths

Querying the Bandwidth List

- Service: EIP (EIP)
- API Version: v3
- Request: `GET /v3/{{project_id}}/eip-bandwidths`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --admin_state
    optional    string    query    - Function description: Filter by broadband status.
  --bandwidth_type
    optional    string    query    - Function description: Specifies the bandwidth type. The default value is share.
    -Value range: share, bgp, telcom, sbgp.
      - share: shared bandwidth
      - bgp: dynamic BGP
      - Telcom: China Unicom
      - sbgp: static BGP
  --billing_info
    optional    string    query    - Function description: filtering based on charging information
  --charge_mode
    optional    string    query    - Function description: charging by traffic, bandwidth, or enhanced 95
    - Value range: bandwidth (charged by bandwidth), traffic (charged by traffic), and 95peak_plus (charged by enhanced 95). If this parameter is not returned or is left empty, bandwidth is used.
    - Restriction: Only the shared bandwidth supports 95peak_plus (charged by enhanced 95peak). When charging by enhanced 95peak, you need to specify the minimum percentage. The default value is 20%.
  --enable_bandwidth_rules
    optional    string    query    - Function description: Filtering based on whether the bandwidth grouping function is enabled
    - Value range: true, false
  --fields
    optional    array<string>    query    display in the form "fields=id&fields=name&..."
     Supported fields：id/name/tenant_id/size/ratio_95peak_plus/ingress_size/bandwidth_type/admin_state/billing_info/charge_mode/type/publicip_info/enable_bandwidth_rules/rule_quota/bandwidth_rules/public_border_group/created_at/updated_at/lock_infos
  --id
    optional    string    query    - Function description: unique identifier of the bandwidth
  --ingress_size
    optional    string    query    - Function description: Filters data based on the cloud access size.
  --limit
    optional    string    query    - Function description: number of returned messages on each page
    -Value range: 1 to [2000], where 2000 is a site-specific item and the specific value is determined by the site.
  --marker
    optional    string    query    - Function description: Indicates the start resource ID for pagination query. If this parameter is left blank, the first page is queried.
  --name
    optional    string    query    - Function description: indicates the broadband name, which is filtered by the broadband name.
  --name_like
    optional    string    query    - Function description: fuzzy query based on the broadband name
  --public_border_group
    optional    string    query    - Function description: Filter by site information.
  --rule_quota
    optional    integer    query    - Function description: Filter by rule value.
  --size
    optional    string    query    - Function description: specifies the bandwidth. There is a minimum limit on the shared bandwidth. The default value is 5 Mbit/s, which may vary according to the site.
    - Value range: 5–2000 Mbit/s by default (The specific scope is subject to the configuration of each region. For details, see the corresponding page on the console.) The minimum unit for adjusting the bandwidth varies according to the bandwidth range.
    - Less than or equal to 300 Mbit/s: The default minimum unit is 1 Mbit/s.
    - 300 Mbit/s to 1000 Mbit/s: The default minimum unit is 50 Mbit/s.
    - Greater than 1000 Mbit/s: The default minimum unit is 500 Mbit/s.
  --tags
    optional    string    query    - Function description: filtering by tag
  --tenant_id
    optional    string    query    - Function description: Filter by tenant_id.
  --type
    optional    string    query    - Function description: bandwidth type, indicating whether the bandwidth is shared.
    - Value range: WHOLE, PER.
      - WHOLE: shared bandwidth
      - PER: exclusive bandwidth
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP ListEipBandwidths/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP ListEipBandwidths/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "admin_state": "value",
    "bandwidth_type": "value",
    "billing_info": "value",
    "charge_mode": "value",
    "enable_bandwidth_rules": "value",
    "fields": [
      "value1"
    ],
    "id": "value",
    "ingress_size": "value",
    "limit": "value",
    "marker": "value",
    "name": "value",
    "name_like": "value",
    "public_border_group": "value",
    "rule_quota": 1,
    "size": "value",
    "tags": "value",
    "tenant_id": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EIP ListEipBandwidths/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  eip_bandwidths.[N].admin_state
    string    - Function description: bandwidth status
    - Value range: normal, frozen
  eip_bandwidths.[N].ingress_size
    integer    - Function description: network access size, in Mbit/s
  eip_bandwidths.[N].rule_quota
    integer    - Function description: rule value. The minimum threshold can be adjusted.
  eip_bandwidths.[N].ratio_95peak_plus
    integer    - Function description: enhanced 95 bandwidth minimum guarantee rate, minimum guarantee rate 20
  eip_bandwidths.[N].enable_bandwidth_rules
    boolean    - Function description: Bandwidth grouping enabled, indicating that the bandwidth grouping rate limiting function is enabled.
  eip_bandwidths.[N].bandwidth_rules.[N].id
    string    - Function Description: Bandwidth rule ID.
  eip_bandwidths.[N].bandwidth_rules.[N].name
    string    - Function Description: Bandwidth Rule Name
  eip_bandwidths.[N].bandwidth_rules.[N].admin_state_up
    boolean    - Function Description: Configuration status. If the value is False, the configuration does not take effect.
  eip_bandwidths.[N].bandwidth_rules.[N].egress_size
    integer    - Function Description: Maximum outbound bandwidth, in Mbit/s.
    - Value range: [0, n], where n is the bandwidth size (size field) of the bandwidth. The value 0 indicates the maximum bandwidth.
  eip_bandwidths.[N].bandwidth_rules.[N].egress_guarented_size
    integer    - Function Description: Specifies the guaranteed outbound bandwidth, in Mbit/s.
    - Value range: [0,x], where x indicates the remaining guaranteed bandwidth.
  eip_bandwidths.[N].bandwidth_rules.[N].publicip_info.[N].publicip_address
    string    - Function Description: Specifies an elastic public IPv4 or IPv6 address.
  eip_bandwidths.[N].bandwidth_rules.[N].publicip_info.[N].publicip_id
    string    - Function Description: Specifies the unique IPv4 or IPv6 address of the elastic public network corresponding to the bandwidth.
  eip_bandwidths.[N].bandwidth_rules.[N].publicip_info.[N].publicip_type
    string    - Function Description: EIP type.
    
    - [Value range: 5_bgp](tag:hk_g42,g42,hk_sbc,sbc)
    
    - [Value range: 5_chinamobile](tag:cmcc)
    
    - [Value range: 5_bgp(Dynamic BGP), 5_mainbgp(Mail BGP)](tag:dt)
    
    - [Value range: 
       - eu-de: 5_bgp(Dynamic BGP), 5_mainbgp(Mail BGP), 5_gray(Dedicated Load Balancer)
       - eu-nl: 5_bgp(Dynamic BGP), 5_mainbgp(Mail BGP)](tag:dt_test)
    - [Value range: 5_bgp(Dynamic BGP), 5_sbgp(Static BGP), 5_youxuanbgp(Preferred BGP)
       - CN South-Guangzhou: 5_bgp, 5_sbgp
       - CN East-Shanghai1: 5_bgp, 5_sbgp
       - CN East-Shanghai2: 5_bgp, 5_sbgp
       - CN North-Beijing1: 5_bgp, 5_sbgp
       - China - Hong Kong: 5_bgp, 5_youxuanbgp
       - Asia Pacific - Bangkok: 5_bgp
       - Asia Pacific - Singapore: 5_bgp
       - Africa - Johannesburg: 5_bgp
       - Southwest - Guiyang I: 5_sbgp
       - CN North-Beijing 4: 5_bgp and 5_sbgp
       - Latin America - Santiago: 5_bgp
       - Latin America - Sao Paulo I: 5_bgp
       - Latin America - Mexico City I: 5_bgp
       - Latin America - Buenos Aires Ali I: 5_bgp
       - Latin America - Lima I: 5_bgp
       - Latin America - Santiago II: 5_bgp
     ](tag:hws,hws_hk)
     - Constraints: 
        - The value must be a specific type supported by the system.
        - The value of publicip_id is an IPv4 port. Therefore, the ["publicip_type"](tag:cmcc, ctc, dt, dt_test, fcs, fcs_dt, fcs_vm, hws_hk, hws_ocb, ocb, tlf, tm, hk_g42, g42, hk_sbc, sbc)["type"](tag:hws) field is not specified and the default value is [5_bgp](tag:ctc, dt, dt_test, fcs, fcs_dt, fcs_vm, g42, hk_g42, hk_sbc, hws, hws_hk, hws_ocb, mix, ocb, sbc, tlf, tm)[5_chinamobile](tag:cmcc).
  eip_bandwidths.[N].bandwidth_rules.[N].publicip_info.[N].publicipv6_address
    string    - Function Description: This field does not exist for IPv4 addresses. For IPv6 addresses, this field is the obtained EIP.
  eip_bandwidths.[N].bandwidth_rules.[N].publicip_info.[N].ip_version
    integer    - Function Description: IP version information
    - Value range: 
     4：IPv4；
     6：IPv6
  eip_bandwidths.[N].public_border_group
    string    - Function description: Specifies the bandwidth AZ attribute, which indicates the center and edge. The default central bandwidth is center.
  eip_bandwidths.[N].bandwidth_type
    string    - Function description: Specifies the bandwidth type. The default value is share.
    -Value range: share, bgp, telcom, sbgp.
      - share: The bandwidth is shared.
      - bgp: dynamic BGP.
      - Telcom: China Unicom.
      - sbgp: static BGP.
  eip_bandwidths.[N].billinginfo
    string    - Function description: bill information
  eip_bandwidths.[N].id
    string    - Function description: unique identifier of the bandwidth
  eip_bandwidths.[N].name
    string    - Function description: bandwidth name
    - Value range: 1 to 64 characters, including digits, letters, underscores (_), hyphens (-), and periods (.).
  eip_bandwidths.[N].publicip_info.[N].publicip_address
    string    - Function Description: Specifies an elastic public IPv4 or IPv6 address.
  eip_bandwidths.[N].publicip_info.[N].publicip_id
    string    - Function Description: Specifies the unique IPv4 or IPv6 address of the elastic public network corresponding to the bandwidth.
  eip_bandwidths.[N].publicip_info.[N].publicip_type
    string    - Function Description: EIP type.
    
    - [Value range: 5_bgp](tag:hk_g42,g42,hk_sbc,sbc)
    
    - [Value range: 5_chinamobile](tag:cmcc)
    
    - [Value range: 5_bgp(Dynamic BGP), 5_mainbgp(Mail BGP)](tag:dt)
    
    - [Value range: 
       - eu-de: 5_bgp(Dynamic BGP), 5_mainbgp(Mail BGP), 5_gray(Dedicated Load Balancer)
       - eu-nl: 5_bgp(Dynamic BGP), 5_mainbgp(Mail BGP)](tag:dt_test)
    - [Value range: 5_bgp(Dynamic BGP), 5_sbgp(Static BGP), 5_youxuanbgp(Preferred BGP)
       - CN South-Guangzhou: 5_bgp, 5_sbgp
       - CN East-Shanghai1: 5_bgp, 5_sbgp
       - CN East-Shanghai2: 5_bgp, 5_sbgp
       - CN North-Beijing1: 5_bgp, 5_sbgp
       - China - Hong Kong: 5_bgp, 5_youxuanbgp
       - Asia Pacific - Bangkok: 5_bgp
       - Asia Pacific - Singapore: 5_bgp
       - Africa - Johannesburg: 5_bgp
       - Southwest - Guiyang I: 5_sbgp
       - CN North-Beijing 4: 5_bgp and 5_sbgp
       - Latin America - Santiago: 5_bgp
       - Latin America - Sao Paulo I: 5_bgp
       - Latin America - Mexico City I: 5_bgp
       - Latin America - Buenos Aires Ali I: 5_bgp
       - Latin America - Lima I: 5_bgp
       - Latin America - Santiago II: 5_bgp
     ](tag:hws,hws_hk)
     - Constraints: 
        - The value must be a specific type supported by the system.
        - The value of publicip_id is an IPv4 port. Therefore, the ["publicip_type"](tag:cmcc, ctc, dt, dt_test, fcs, fcs_dt, fcs_vm, hws_hk, hws_ocb, ocb, tlf, tm, hk_g42, g42, hk_sbc, sbc)["type"](tag:hws) field is not specified and the default value is [5_bgp](tag:ctc, dt, dt_test, fcs, fcs_dt, fcs_vm, g42, hk_g42, hk_sbc, hws, hws_hk, hws_ocb, mix, ocb, sbc, tlf, tm)[5_chinamobile](tag:cmcc).
  eip_bandwidths.[N].publicip_info.[N].publicipv6_address
    string    - Function Description: This field does not exist for IPv4 addresses. For IPv6 addresses, this field is the obtained EIP.
  eip_bandwidths.[N].publicip_info.[N].ip_version
    integer    - Function Description: IP version information
    - Value range: 
     4：IPv4；
     6：IPv6
  eip_bandwidths.[N].type
    string    - Function description: bandwidth type, indicating whether the bandwidth is shared.
    - - Value range: WHOLE, PER.
     WHOLE indicates the shared bandwidth. PER: exclusive bandwidth
  eip_bandwidths.[N].size
    integer    - Function description: bandwidth size
    Value range: 5–2000 Mbit/s by default (The specific scope is subject to the configuration of each region. For details, see the corresponding page on the console.)
  eip_bandwidths.[N].tenant_id
    string    - Function description: ID of the project to which a user belongs
  eip_bandwidths.[N].tags.[N]
    array<string>    - Function description: "Public EIP Label"
  eip_bandwidths.[N].created_at
    string    - Specifies the time when a resource is created. The UTC time is used. The format is YYYY-MM-DDTHH:MM:SS.
  eip_bandwidths.[N].updated_at
    string    - Specifies the time when a resource is updated. The UTC time is used. The format is YYYY-MM-DDTHH:MM:SS.
  page_info.previous_marker
    string    Indicates the marker value of the previous page during page turning.
  page_info.next_marker
    string    This parameter is used as the marker value of the next page during page turning.
  page_info.current_count
    integer    Total number of data records on the current page
  request_id
    string    Number of the request.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "eip_bandwidths": [
    {
      "admin_state": "NORMAL",
      "bandwidth_rules": [],
      "bandwidth_type": "bgp",
      "created_at": "2023-05-17T02:06:49Z",
      "enable_bandwidth_rules": false,
      "id": "08b4700e-cc3c-4aed-a35a-66022bcbd0f6",
      "ingress_size": 10,
      "name": "bandwidth-838f",
      "public_border_group": "center",
      "publicip_info": [
        {
          "ip_version": 4,
          "publicip_address": "10.83.15.65",
          "publicip_id": "e73fcc26-c009-4ea3-9b57-d546359bda38",
          "publicip_type": "5_bgp",
          "publicipv6_address": null
        }
      ],
      "ratio_95peak_plus": null,
      "rule_quota": 0,
      "size": 10,
      "tags": [],
      "tenant_id": "cb576f8cf0df40b8bb6cea0a1765c569",
      "type": "PER",
      "updated_at": "2023-05-17T02:06:49Z"
    }
  ],
  "page_info": [
    {
      "current_count": 1,
      "next_marker": "08b4700e-cc3c-4aed-a35a-66022bcbd0f6",
      "previous_marker": "08b4700e-cc3c-4aed-a35a-66022bcbd0f6"
    }
  ],
  "request_id": "4e5945ddd409f306b3cb4fd921a45390"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
