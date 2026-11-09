# RemovePublicipsFromSharedBandwidth

Remove an EIP from a shared bandwidth.

- Service: EIP (EIP)
- API Version: v2
- Request: `POST /v2.0/{{project_id}}/bandwidths/{{bandwidth_id}}/remove`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --bandwidth_id
    required    string    path    Bandwidth ID, which uniquely identifies the bandwidth
  --bandwidth.charge_mode
    required    string    body    After an EIP is removed from a shared bandwidth, a dedicated bandwidth will be allocated to the EIP, and you will be billed for the dedicated bandwidth.
     Whether the dedicated bandwidth used by the EIP that has been removed from a shared bandwidth is billed by traffic or by bandwidth size. (bandwidth/traffic)
  --bandwidth.publicip_info.[N].publicip_id
    required    string    body    ID of the EIP or IPv6 port that uses the bandwidth
  --bandwidth.size
    required    integer    body    After an EIP is removed from a shared bandwidth, a dedicated bandwidth will be allocated to the EIP, and you will be billed for the dedicated bandwidth.
     The size (Mbit/s) of the dedicated bandwidth used by the EIP that has been removed from a shared bandwidth. The value ranges from 1 Mbit/s to 2000 Mbit/s. The value may vary by site and is also related to the bandwidth billing option (bandwidth/traffic).
  --bandwidth.publicip_info.[N].publicip_type
    optional    string    body    If the publicip_id value is the EIP ID, this parameter will be ignored. If publicip_id is the ID of the IPv6 port, this parameter must be set to 5_dualStack. This only applies to the CN North-Beijing4 region.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP RemovePublicipsFromSharedBandwidth/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP RemovePublicipsFromSharedBandwidth/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bandwidth": {
      "charge_mode": "bandwidth",
      "publicip_info": [
        {
          "publicip_id": "string",
          "publicip_type": "string"
        }
      ],
      "size": 0
    }
  },
  "path": {
    "bandwidth_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EIP RemovePublicipsFromSharedBandwidth/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
