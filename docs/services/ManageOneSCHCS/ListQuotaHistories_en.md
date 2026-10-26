# ListQuotaHistories

Querying the quota change history of VDC quotas or quota units.

call the sample for curl:
```
curl -i -H "Accept: application/json" -X GET "https://ip:port/rest/vdc/v3.0/quotas/ee236bef-56f7-4a87-841d-d2db9d8f613d/history"
```
|SLA Item|Definition|
|-----|-----|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.0/quotas/{{container_id}}/history`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --container_id
    required    string    path    VDC ID or EP ID,A string of 1 to 36 characters that contain lowercase letters, digits, and hyphens (-).
  --limit
    optional    integer    query    number of per page.
  --quota_change_id
    optional    string    query    Quota change id.
  --region_id
    optional    string    query    region id.
  --service_id
    optional    string    query    service id.
  --start
    optional    integer    query    query start position.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListQuotaHistories --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListQuotaHistories --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "container_id": "value"
  },
  "query": {
    "limit": 1,
    "quota_change_id": "value",
    "region_id": "value",
    "service_id": "value",
    "start": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListQuotaHistories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "histories": [
    {
      "container_id": "xxxx",
      "create_at": 1685018092249,
      "id": "40c0519a-6a08-4f3e-81b5-ef56e7471ca7",
      "name": "zcy_admin",
      "order_id": "20230523193332342902907",
      "quotas": [
        {
          "az_id": "fsp137.type1",
          "az_name": "Shenzhen Environmental Computing Zone",
          "cloud_infra_id": "FUSION_CLOUD_cn-global-137",
          "cloud_infra_name": "OpenStack_cn-global-137",
          "new_quota": 500,
          "old_quota": -1,
          "parent_id": "instances",
          "region_id": "cn-global-137",
          "region_name": "{\"zh_cn\":\"Shenzhen Environment\",\"en_us\":\"Shenzhen Environment\"}",
          "resource_id": "instances",
          "resource_name": "{\"en_us\":\"Instances\",\"zh_cn\":\"instance\"}",
          "service_id": "evs",
          "service_name": "{\"en_us\":\"Elastic Volume Service\",\"zh_cn\":\"Elastic Volume Service\"}",
          "unit": "{\"en_us\":\"\",\"zh_cn\":\"\"}"
        }
      ]
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
