# ListQuotaIndicator

This API is used to query cloud service quota items.

call the sample for curl:
```
curl -i -H "Accept: application/json" -X GET "https://accessip:port/rest/vdc/v3.0/quotas/indicators?start=0&limit=10"
```
|SLA Item|Definition|
|-----|-----|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|210 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.1/quotas/indicators`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    optional    string    query    Indicates the tenant ID based on which quota items are queried.
  --limit
    optional    integer    query    Indicates the maximum number of records displayed on each page. The value ranges from 1 to 2000. The default value is 2000.
  --region_id
    optional    string    query    Indicates the region ID based on which quota items are queried.
  --start
    optional    integer    query    Indicates the start position of pagination query. The value ranges from 0 to 2147483647. The default value is 0. Indicates the tenant ID based on which quota items are queried.
  --vdc_id
    optional    string    query    Indicates the VDC ID based on which quota items are queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListQuotaIndicator --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListQuotaIndicator --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "domain_id": "value",
    "limit": 1,
    "region_id": "value",
    "start": 1,
    "vdc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListQuotaIndicator --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quota_indicators": [
    {
      "az_id": "",
      "az_name": null,
      "cloud_infra_id": "FUSION_CLOUD_arm-hcsb-1",
      "cloud_infra_name": "OpenStack_arm-hcsb-1",
      "cloud_infra_type": "FUSION_CLOUD",
      "data_type": "1",
      "default_limit": 0,
      "description": "",
      "directive": "0",
      "display": "{\"en_us\":\"AstroZero\",\"zh_cn\":\"AstroZero\"}",
      "enabled": true,
      "endpoint_id": "appcube",
      "global_level": false,
      "id": "30427665EB0F4505B5289579060246DB",
      "is_sla": false,
      "max": 20,
      "min": 0,
      "name": "appcube_instance",
      "order_no": 3,
      "parent": "appcube_instance",
      "parent_id": "30427665EB0F4505B5289579060246DB",
      "region_id": "arm-hcsb-1",
      "region_name": "{\"en_us\":\"B Environment\",\"zh_cn\":\"B Environment\"}",
      "resource": null,
      "service_id": "appcube",
      "service_name": "{\"en_us\":\"Astro Zero\",\"zh_cn\":\"Astro Zero\"}",
      "unit": "{\"en_us\":\"set\",\"zh_cn\":\"set\"}",
      "withholding": true
    }
  ],
  "total": 184
}
```

## Common Error Codes

No built-in error code data for this service.
