# UpdateVdcExternalNetworks

Allocating an external network to a tenant or canceling the allocation of an external network to a tenant.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://ip:port/rest/vdc/v3.0/vdcs/external-networks/05143f34-99a4-49c9-8c7a-eaac5880ad08"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/vdc/v3.0/vdcs/external-networks/{{network_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --network_id
    required    string    path    External network ID, A string of 1 to 36 characters that contain lowercase letters, digits, and hyphens (-).
  --associateAction
    required    boolean    body    Indicates whether to allocate the external network to the tenant. Value true indicates that the external network is to be allocated to the tenant. Value false indicates that the allocation of the external network is to be canceled.
  --cloudInfraId
    required    string    body    Indicates the resource pool ID, which can contain 1 to 64 characters.
  --networkName
    required    string    body    Indicates the name of the network to be allocated. The value can contain 1 to 36 characters. Only Chinese characters, letters, digits, hyphens (-), and underscores (_) are allowed
  --resource_id
    required    string    body    VDC ID of level one, A string of 1 to 36 characters that contain lowercase letters, digits, and hyphens (-).
  --inherit
    optional    boolean    body    Indicates whether external networks can be allocated to all resource spaces under the tenant. If yes, set this parameter to true. If no, set it to false. The default value is true.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS UpdateVdcExternalNetworks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateVdcExternalNetworks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "associateAction": true,
    "cloudInfraId": "value",
    "inherit": true,
    "networkName": "value",
    "resource_id": "value"
  },
  "path": {
    "network_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS UpdateVdcExternalNetworks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
