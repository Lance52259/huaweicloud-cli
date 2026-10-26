# ListQuotaSwitches

Query vpc service quota indicators.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://accessip:port/rest/vdc/v3.0/quotas/switches"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|210 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.0/quotas/switches`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --cloud_infra_id
    optional    string    query    Cloud infra ID that contains 1 to 255 characters.
  --cloud_infra_type
    optional    string    query    Cloud infra type that contains 1 to 255 characters. For example, FUSION_CLOUD and NFVI.
  --region_id
    optional    string    query    Region ID that contains 1 to 255 characters.
  --service_id
    optional    string    query    Service ID that contains 1 to 255 characters. For example, vpc.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListQuotaSwitches --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListQuotaSwitches --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "cloud_infra_id": "value",
    "cloud_infra_type": "value",
    "region_id": "value",
    "service_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListQuotaSwitches --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "services": [
    {
      "cloud_infra_id": "FUSION_CLOUD_c-env-1",
      "cloud_infra_type": "FUSION_CLOUD",
      "quotas": [
        "vpc",
        "subnet",
        "securityGroup",
        "securityGroupRule",
        "publicIp",
        "vpn",
        "firewall",
        "loadbalancer",
        "listener",
        "vpcPeer",
        "physicalConnect",
        "shared_bandwidth",
        "endpoint",
        "endpoint_service"
      ],
      "region_id": "c-env-1",
      "service_id": "vpc"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
