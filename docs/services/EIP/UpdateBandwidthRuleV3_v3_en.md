# UpdateBandwidthRuleV3

This API is used to update a bandwidth grouping rule.

- Service: EIP (EIP)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/eip/bandwidths/{{bandwidth_id}}/bandwidth-rules/{{bandwidth_rules_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --bandwidth_id
    required    string    path    Bandwidth ID, which uniquely identifies the bandwidth. This ID can be obtained from the details page of a yearly/monthly EIP.
  --bandwidth_rules_id
    required    string    path    Bandwidth rule ID, which uniquely identifies the bandwidth rule.
  --bandwidth_rule.admin_state_up
    optional    boolean    body    - Definition: Whether the bandwidth grouping rule is enabled or not.
  --bandwidth_rule.description
    optional    string    body    - Definition: Bandwidth grouping rule description.
  --bandwidth_rule.egress_guarented_size
    optional    integer    body    - Definition: Guaranteed outbound bandwidth in Mbit/s.
  --bandwidth_rule.egress_size
    optional    integer    body    - Definition: Outbound bandwidth in Mbit/s.
  --bandwidth_rule.name
    optional    string    body    - Definition: Bandwidth rule name.
    - Range:The value can contain 1 to 64 characters, including letters, digits, underscores (_), and hyphens (-). If the value is left blank, the name is not changed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP UpdateBandwidthRuleV3/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP UpdateBandwidthRuleV3/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bandwidth_rule": {
      "admin_state_up": true,
      "description": "string",
      "egress_guarented_size": 0,
      "egress_size": 0,
      "name": "string"
    }
  },
  "path": {
    "bandwidth_id": "value",
    "bandwidth_rules_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EIP UpdateBandwidthRuleV3/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  bandwidth_rule.id
    string    - Definition: Bandwidth grouping rule ID, which uniquely identifies the bandwidth grouping rule.
  bandwidth_rule.name
    string    - Definition: Bandwidth rule name.
    - Range: The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  bandwidth_rule.description
    string    - Definition: Bandwidth rule description.
    - Range: The value can contain 1 to 255 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  bandwidth_rule.bandwidth_id
    string    - Definition: Bandwidth ID, which uniquely identifies the bandwidth.
  bandwidth_rule.admin_state_up
    boolean    - Definition: Configuration status. The value **False** indicates that the configuration does not take effect.
  bandwidth_rule.egress_size
    integer    - Definition: Maximum outbound bandwidth in Mbit/s.
    - The value range ranges from **0** to *n*, where *n* indicates the bandwidth size. If the value is set to **0**, the maximum bandwidth size will be used.
  bandwidth_rule.egress_guarented_size
    integer    - Definition: Guaranteed outbound bandwidth in Mbit/s.
    - The value ranges from **0** to *x*, where *x* indicates the remaining bandwidth.
  bandwidth_rule.publicip_info.[N].publicip_address
    string    - Definition: EIP or IPv6 port address.
  bandwidth_rule.publicip_info.[N].publicip_id
    string    - Definition: ID of the EIP or IPv6 port that uses the bandwidth.
  bandwidth_rule.publicip_info.[N].publicip_type
    string    - Definition: EIP type.
    
    - [Range: **5_bgp**](tag:hk_g42,g42,hk_sbc,sbc,srg)
    
    - [Range: **5_chinamobile**](tag: cmcc)
    
    - [Range: **5_bgp** (Dynamic BGP) and **5_mainbgp** (Mail BGP)](tag:dt)
    
    - [Range:
       - For region eu-de: **5_bgp** (Dynamic BGP), **5_mainbgp** (Mail BGP), and **5_gray** (Dedicated Load Balancer)
       - For region eu-nl: **5_bgp** (Dynamic BGP) and **5_mainbgp** (Mail BGP)](tag:dt_test)
    - [Range: The value can be **5_bgp** (dynamic BGP), **5_sbgp** (static BGP), or **5_youxuanbgp** (premium BGP).
       - CN South-Guangzhou: **5_bgp** and **5_sbgp**
       - CN East-Shanghai1: **5_bgp** and **5_sbgp**
       - CN East-Shanghai2: **5_bgp** and **5_sbgp**
       - CN North-Beijing1: **5_bgp** and **5_sbgp**
       - CN-Hong Kong: **5_bgp** and **5_youxuanbgp**
       - AP-Bangkok: **5_bgp**
       - AP-Singapore: **5_bgp**
       - AF-Johannesburg: **5_bgp**
       - CN Southwest-Guiyang1: **5_sbgp**
       - CN North-Beijing4: **5_bgp** and **5_sbgp**
       - LA-Santiago: **5_bgp**
       - LA-Sao Paulo1: **5_bgp**
       - LA-Mexico City1: **5_bgp**
       - LA-Buenos Aires1: **5_bgp**
       - LA-Lima1: **5_bgp**
       - LA-Santiago2: **5_bgp**
    ](tag:hws,hws_hk)
     - Constraints:
        - The configured value must be supported by the system.
        - **publicip_id** is an IPv4 port. If ["publicip_type"](tag:cmcc,ctc,dt,dt_test,fcs,fcs_dt,fcs_vm,hws_hk,hws_ocb,ocb,tlf,tm,hk_g42,g42,hk_sbc,sbc)["type"](tag:hws,srg) is not specified, the default value is [5_bgp](tag:ctc,dt,dt_test,fcs,fcs_dt,fcs_vm,g42,hk_g42,hk_sbc,hws,srg,hws_hk,hws_ocb,mix,ocb,sbc,tlf,tm)[5_chinamobile](tag:cmcc).
  bandwidth_rule.publicip_info.[N].publicipv6_address
    string    - Definition: Obtained EIP if IPv6 EIPs are available. This parameter does not exist if only IPv4 EIPs are available.
  bandwidth_rule.publicip_info.[N].ip_version
    integer    - IP address version.
    - Range:
      - **4**: IPv4
      - **6**: IPv6
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bandwidth_rule": {
    "admin_state_up": true,
    "bandwidth_id": "c7cf9045-bd79-4195-99ea-7194a20c2e48",
    "egress_guarented_size": "5,",
    "egress_size": "10,",
    "id": "c7cf9045-bd79-4195-99ea-7194a20c2e48",
    "name": "bandwidth_rule_2",
    "publicip_info": [
      {
        "ip_version": 4,
        "publicip_address": "161.x.x.9",
        "publicip_id": "6285e7be-fd9f-497c-bc2d-dd0bdea6efe0",
        "publicip_type": "5_bgp"
      }
    ]
  },
  "request_id": "4a06c169-cc67-4d94-a786-2d70ef09b100"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
