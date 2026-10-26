# UpdateGlobalConnectionBandwidth

This API is used to update a global connection bandwidth.

- Service: CC (CC)
- API Version: v3
- Request: `PUT /v3/{{domain_id}}/gcb/gcbandwidths/{{id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --id
    required    string    path    Instance ID.
  --globalconnection_bandwidth
    required    object    body    -
  --globalconnection_bandwidth.binding_service
    optional    string    body    Instance type.
    
    - **Cloud Connect**: cloud connection
    - **GEIP**: global EIP
    - **GCN**: central network
    - **GSN**: site network
    - **ALL**: all instance types
  --globalconnection_bandwidth.charge_mode
    optional    string    body    Billing option. By default, billing by bandwidth capacity is enabled. Standard 95th percentile bandwidth billing is controlled using a whitelist.
    
    Value options:
    
    - **bwd**: billing by bandwidth capacity
    - **95**: standard 95th percentile bandwidth billing
    - **95avr**: average daily 95th percentile bandwidth
  --globalconnection_bandwidth.description
    optional    string    body    Resource description. Angle brackets (<>) are not allowed.
  --globalconnection_bandwidth.name
    optional    string    body    Instance name.
  --globalconnection_bandwidth.size
    optional    integer    body    The capacity of a global connection bandwidth, in Mbit/s.
    
    Value range: 2 Mbit/s to 300 Mbit/s
  --globalconnection_bandwidth.sla_level
    optional    string    body    Class of a global connection bandwidth. There are three classes: platinum, gold, and silver. The default class is gold. Other options are controlled by whitelists.
    
    - **Pt**: Platinum
    - **Au**: Gold
    - **Ag**: Silver
  --globalconnection_bandwidth.spec_code_id
    optional    string    body    UUID of a line specification code.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC UpdateGlobalConnectionBandwidth/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC UpdateGlobalConnectionBandwidth/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "globalconnection_bandwidth": {
      "binding_service": "value",
      "charge_mode": "value",
      "description": "value",
      "name": "value",
      "size": 1,
      "sla_level": "value",
      "spec_code_id": "value"
    }
  },
  "path": {
    "domain_id": "value",
    "id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC UpdateGlobalConnectionBandwidth/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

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
    "frozen": "false,",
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
