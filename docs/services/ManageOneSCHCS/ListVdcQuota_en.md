# ListVdcQuota

Query the vdc quotas.
call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET  "https://ip:port/rest/vdc/v3.2/vdcs/{vdc_id}/quotas"
```
|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|240 times/minute|
|Throughput|20 times/second|
|TP50 request latency|2500 ms|
|TP99.9 request latency|5000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.2/vdcs/{{vdc_id}}/quotas`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --vdc_id
    required    string    path    VDC ID.
  --az_id
    optional    string    query    Query the tenant quotas by az id.
  --cloud_infra_id
    optional    string    query    Cloud infra ID.
  --limit
    optional    integer    query    Maximum number of items displayed on each page. The value ranges from 1 to 3. The default value is 3.
  --region_id
    optional    string    query    Query the tenant quotas by region id.
  --service_id
    optional    string    query    Query the tenant quotas by service id.
  --start
    optional    integer    query    Start page of the pagination query. The value ranges from 0 to 2147483647. The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListVdcQuota --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListVdcQuota --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "vdc_id": "value"
  },
  "query": {
    "az_id": "value",
    "cloud_infra_id": "value",
    "limit": 1,
    "region_id": "value",
    "service_id": "value",
    "start": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListVdcQuota --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "services": [
    {
      "quotas": [
        {
          "az_id": "fsp106.type1",
          "az_name": "xxx",
          "cloud_infra_id": "FUSION_CLOUD_cn-global-1",
          "cloud_infra_name": "OpenStack_cn-global-1",
          "current_quota_allocated": -1,
          "current_quota_left": -1,
          "description": "",
          "down_quota_allocated": 0,
          "down_quota_used": 0,
          "parent_id": "publicIp",
          "quota_allocated": 0,
          "quota_left": -1,
          "quota_limit": 10,
          "quota_used": 10,
          "region_id": "cn-global-1",
          "region_name": "{\"zh_cn\":\"North China\",\"en_us\":\"North China\"}",
          "resource_id": "publicIp",
          "resource_name": "{\"zh_cn\":\"Elastic IP Addresses\",\"en_us\":\"Elastic IP Addresses\"}",
          "unit": "{\"zh_cn\":\"\",\"en_us\":\"\"}"
        },
        {
          "az_id": "fsp106.type1",
          "az_name": "xxx",
          "cloud_infra_id": "FUSION_CLOUD_cn-global-1",
          "cloud_infra_name": "OpenStack_cn-global-1",
          "current_quota_allocated": -1,
          "current_quota_left": -1,
          "description": "",
          "down_quota_allocated": 0,
          "down_quota_used": 0,
          "parent_id": "loadbalancer",
          "quota_allocated": 0,
          "quota_left": -1,
          "quota_limit": 50,
          "quota_used": 10,
          "region_id": "cn-global-1",
          "region_name": "{\"zh_cn\":\"North China\",\"en_us\":\"North China\"}",
          "resource_id": "loadbalancer",
          "resource_name": "{\"zh_cn\":\"Elastic Load Balancers\",\"en_us\":\"Elastic Load Balancers\"}",
          "unit": "{\"zh_cn\":\"\",\"en_us\":\"\"}"
        }
      ],
      "service_id": "vpc",
      "service_name": "{\"zh_cn\":\"Virtual Private Cloud\",\"en_us\":\"Virtual Private Cloud\"}"
    }
  ],
  "total": 2
}
```

## Common Error Codes

No built-in error code data for this service.
