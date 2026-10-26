# ListBandwidthRule

This API is used to query all grouping rules of a specified bandwidth.

- Service: EIP (EIP)
- API Version: v3
- Request: `GET /v3/{{project_id}}/eip/bandwidths/{{bandwidth_id}}/bandwidth-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --bandwidth_id
    required    string    path    Bandwidth ID, which uniquely identifies the bandwidth.
  --admin_state_up
    optional    string    query    - Definition: Filter by **admin_state_up**.
  --egress_guarented_size
    optional    string    query    - Definition: Filter by **egress_guarented_size**.
  --egress_size
    optional    string    query    - Definition: Filter by **egress_size**.
  --fields
    optional    string    query    - Definition: Field. Format: \"fields=id&fields=name&...
    - Supported fields: **id**, **name**, **egress_size**, **egress_guarented_size**, **ingress_size**, **ingress_guarented_size**, and **admin_state_up**
  --id
    optional    string    query    - Definition: Filter by ID.
  --limit
    optional    integer    query    - Definition: Number of resources returned on each page.
    - Range: 1 to 2000
  --marker
    optional    string    query    - Definition: Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --name
    optional    string    query    - Definition: Filter by name.
  --sort_dir
    optional    string    query    - Definition: Sorting direction.
    - The value can be **asc** or **desc**.
  --sort_key
    optional    string    query    - Definition: Sort. Format: \"sort_key=id
    - Supported fields: **id**, **name**, **egress_size**, and **egress_guarented_size**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP ListBandwidthRule/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP ListBandwidthRule/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "bandwidth_id": "value",
    "project_id": "value"
  },
  "query": {
    "admin_state_up": "value",
    "egress_guarented_size": "value",
    "egress_size": "value",
    "fields": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EIP ListBandwidthRule/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  bandwidth_rules.[N].id
    string    - Definition: Bandwidth grouping rule ID, which uniquely identifies the bandwidth grouping rule.
  bandwidth_rules.[N].name
    string    - Definition: Bandwidth rule name.
    - Range: The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  bandwidth_rules.[N].description
    string    - Definition: Bandwidth rule description.
    - Range: The value can contain 1 to 255 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  bandwidth_rules.[N].bandwidth_id
    string    - Definition: Bandwidth ID, which uniquely identifies the bandwidth.
  bandwidth_rules.[N].admin_state_up
    boolean    - Definition: Configuration status. The value **False** indicates that the configuration does not take effect.
  bandwidth_rules.[N].egress_size
    integer    - Definition: Maximum outbound bandwidth in Mbit/s.
    - The value range ranges from **0** to *n*, where *n* indicates the bandwidth size. If the value is set to **0**, the maximum bandwidth size will be used.
  bandwidth_rules.[N].egress_guarented_size
    integer    - Definition: Guaranteed outbound bandwidth in Mbit/s.
    - The value ranges from **0** to *x*, where *x* indicates the remaining bandwidth.
  bandwidth_rules.[N].publicip_info.[N].publicip_address
    string    - Definition: EIP or IPv6 port address.
  bandwidth_rules.[N].publicip_info.[N].publicip_id
    string    - Definition: ID of the EIP or IPv6 port that uses the bandwidth.
  bandwidth_rules.[N].publicip_info.[N].publicip_type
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
  bandwidth_rules.[N].publicip_info.[N].publicipv6_address
    string    - Definition: Obtained EIP if IPv6 EIPs are available. This parameter does not exist if only IPv4 EIPs are available.
  bandwidth_rules.[N].publicip_info.[N].ip_version
    integer    - IP address version.
    - Range:
      - **4**: IPv4
      - **6**: IPv6
  page_info.previous_marker
    string    Indicates the marker value of the previous page during page turning.
  page_info.next_marker
    string    This parameter is used as the marker value of the next page during page turning.
  page_info.current_count
    integer    Total number of data records on the current page
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bandwidth_rules": [
    {
      "admin_state_up": true,
      "bandwidth_id": "065162a2-8166-4d0d-ab1e-4b8d192c330c",
      "description": null,
      "egress_guarented_size": 0,
      "egress_size": 0,
      "id": "063c367d-8480-4e5e-a80e-56adaccc030b",
      "name": "v3eip",
      "publicip_info": {
        "ip_version": 4,
        "publicip_address": "161.xx.xx.9",
        "publicip_id": "6285e7be-fd9f-497c-bc2d-dd0bdea6efe0",
        "publicip_type": "5_bgp"
      }
    },
    {
      "admin_state_up": true,
      "bandwidth_id": "065162a2-8166-4d0d-ab1e-4b8d192c330c",
      "description": null,
      "egress_guarented_size": 0,
      "egress_size": 0,
      "id": "a79fd11a-047b-4f5b-8f12-99c178cc780a",
      "name": "222",
      "publicip_info": {
        "ip_version": 4,
        "publicip_address": "161.xx.xx.13",
        "publicip_id": "4ca21961-8e52-4ff4-b9c5-af2dcc2c7b50",
        "publicip_type": "5_bgp"
      }
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": "1e323ebc-4fff-4cf7-ae3f-c4e2f2a46bad",
    "previous_marker": "11b1ef2d-1d62-4578-9e57-fd566b7a3eea"
  },
  "request_id": "dd5d37aa-b3c3-4e8a-934f-c8f73c83eb56"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
