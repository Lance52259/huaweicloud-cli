# CreateGlobalConnectionBandwidth

This API is used to create a global connection bandwidth.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/gcb/gcbandwidths`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --globalconnection_bandwidth
    required    object    body    -
  --globalconnection_bandwidth.bordercross
    required    boolean    body    Cross-border attribute of a global connection bandwidth.
  --globalconnection_bandwidth.charge_mode
    required    string    body    Billing option. By default, billing by bandwidth capacity is enabled. Standard 95th percentile bandwidth billing is controlled using a whitelist.
    
    Value options:
    
    - **bwd**: billing by bandwidth capacity
    - **95**: standard 95th percentile bandwidth billing
    - **95avr**: average daily 95th percentile bandwidth
  --globalconnection_bandwidth.name
    required    string    body    Instance name.
  --globalconnection_bandwidth.size
    required    integer    body    The capacity of a global connection bandwidth, in Mbit/s.
    
    Value range: 2 Mbit/s to 300 Mbit/s
  --globalconnection_bandwidth.type
    required    string    body    Type of a global connection bandwidth.
    
    - **TrsArea**: cross-geographic-region bandwidth
    - **Area**: geographic-region bandwidth
    - **SubArea**: region bandwidth
    - **Region**: multi-city bandwidth
  --globalconnection_bandwidth.description
    optional    string    body    Resource description. Angle brackets (<>) are not allowed.
  --globalconnection_bandwidth.enterprise_project_id
    optional    string    body    ID of the enterprise project that the resource belongs to.
  --globalconnection_bandwidth.local_area
    optional    string    body    Local access point. This parameter is used together with **remote_area** to describe the applicability of a global connection bandwidth.
    The value can contain 1 to 64 characters, including digits, letters, underscores (_), hyphens (-), and periods (.). The site code is obtained through API calls. If the bandwidth type is **Region**, this parameter is optional. For other types, this parameter is mandatory.
  --globalconnection_bandwidth.remote_area
    optional    string    body    Remote access point. This parameter is used together with **local_area** to describe the applicability of a global connection bandwidth.
    The value can contain 1 to 64 characters, including digits, letters, underscores (_), hyphens (-), and periods (.). The site code is obtained through API calls. If the bandwidth type is **Region**, this parameter is optional. For other types, this parameter is mandatory.
  --globalconnection_bandwidth.sla_level
    optional    string    body    Class of a global connection bandwidth. There are three classes: platinum, gold, and silver. The default class is gold. Other options are controlled by whitelists.
    
    - **Pt**: Platinum
    - **Au**: Gold
    - **Ag**: Silver
  --globalconnection_bandwidth.spec_code_id
    optional    string    body    UUID of a line specification code.
  --globalconnection_bandwidth.tags.[N].key
    optional    string    body    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  --globalconnection_bandwidth.tags.[N].value
    optional    string    body    Tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC CreateGlobalConnectionBandwidth/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC CreateGlobalConnectionBandwidth/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "globalconnection_bandwidth": {
      "bordercross": true,
      "charge_mode": "value",
      "description": "value",
      "enterprise_project_id": "value",
      "local_area": "value",
      "name": "value",
      "remote_area": "value",
      "size": 1,
      "sla_level": "value",
      "spec_code_id": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "type": "value"
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC CreateGlobalConnectionBandwidth/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "globalconnection_bandwidth": {
    "binding_service": "CC",
    "bordercross": false,
    "charge_mode": "bwd",
    "created_at": "2024-01-24T08:26:41.914Z",
    "description": "description",
    "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
    "enable_share": false,
    "enterprise_project_id": "0c478f9e-73a4-4c45-b9bc-b2c3bfc0d4c0",
    "frozen": false,
    "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "instances": [],
    "local_site_code": "site-def",
    "name": "name",
    "remote_site_code": "site-abc",
    "size": 100,
    "sla_level": "Au",
    "spec_code_id": "",
    "tags": [],
    "type": "Region",
    "updated_at": "2024-01-24T08:26:41.914Z"
  },
  "request_id": "1b90e4762e3090961a30ca3a712dc0ed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
