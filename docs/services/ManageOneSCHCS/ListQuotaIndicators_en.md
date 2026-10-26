# ListQuotaIndicators

Query cloud service quota metric list.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://accessip:port/rest/vdc/v3.0/quotas/indicators?start=0&limit=10"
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
- Request: `GET /rest/vdc/v3.0/quotas/indicators`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --cloud_infra_type
    optional    string    query    cloud infra name. A string of 1 to 255 characters. Sample values ("FUSION_CLOUD", "FC", "NFVI", "AWS", "Azure")
  --limit
    optional    integer    query    number of per page.
  --name
    optional    string    query    indicator name. A string of 1 to 255 characters.
  --scene
    optional    string    query    application scenes, '1' for resource management tenant, and '0' for VDC.
  --start
    optional    integer    query    query start position.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListQuotaIndicators --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListQuotaIndicators --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "cloud_infra_type": "value",
    "limit": 1,
    "name": "value",
    "scene": "value",
    "start": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListQuotaIndicators --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quota_indicators": [
    {
      "cloud_infra_type": "FUSION_CLOUD",
      "default_limit": 0,
      "description": "",
      "directive": "1",
      "display": "{\"zh_cn\":\"hcsc_net_sas\",\"en_us\":\"hcsc_net_sas\"}",
      "enabled": true,
      "endpoint_id": "evs",
      "id": "FA163EA5A9CD10500ACFF37F6B0507F9",
      "is_sla": false,
      "max": 2147483647,
      "min": 0,
      "name": "x86_business_type_01",
      "order_no": 0,
      "parent_id": null,
      "resource": null,
      "service_id": "evs",
      "service_name": "{\"en_us\":\"Elastic Volume Service\",\"zh_cn\":\"Elastic Volume Service\"}",
      "unit": "{\"zh_cn\":\"GB\",\"en_us\":\"GB\"}"
    }
  ],
  "total": 253
}
```

## Common Error Codes

No built-in error code data for this service.
