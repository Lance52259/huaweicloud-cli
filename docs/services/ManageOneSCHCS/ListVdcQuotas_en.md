# ListVdcQuotas

Collect statistics on the details of quota units that are in progress and have quotas set in the current VDC.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.0/vdcs/113f4394-2f54-472f-b03f-aacbd98f9cb4/quotas"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|600 times/minute|
|Throughput|200 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.0/vdcs/{{vdc_id}}/quotas`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --vdc_id
    required    string    path    VDC ID,A string of 1 to 36 characters that contain lowercase letters, digits, and hyphens (-).
  --limit
    optional    integer    query    Maximum number of items displayed on each page. Default query for all. The value ranges from 1 to 100.
  --need_update_check
    optional    boolean    query    Indicates whether obtains the maximum and minimum values that can be set for a VDC.
  --region_id
    optional    string    query    Indicates the region ID, which can contain 1 to 64 characters.
  --service_id
    optional    string    query    Indicates the quota service ID, which can contain 1 to 255 characters.
  --start
    optional    integer    query    Start page of the pagination query. The value ranges from 0 to 2147483647. The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListVdcQuotas --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListVdcQuotas --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "vdc_id": "value"
  },
  "query": {
    "limit": 1,
    "need_update_check": true,
    "region_id": "value",
    "service_id": "value",
    "start": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListVdcQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": [
    {
      "allQuotas": "1",
      "cloudFederationRate": null,
      "enterpriseId": null,
      "regionNum": 1,
      "regions": [
        {
          "action": null,
          "cloudInfras": [
            {
              "availableZones": [
                {
                  "az_id": "azcong.dc0",
                  "extend_param": "{\"cloud_location\":\"localcloud\"}",
                  "name": "azcong.dc0",
                  "quotas": [
                    {
                      "action": null,
                      "resources": [
                        {
                          "local_limit": 20,
                          "local_used": 0,
                          "max": -1,
                          "min": 0,
                          "other_limit": 0,
                          "other_used": 0,
                          "resource": "instances"
                        },
                        {
                          "local_limit": 20,
                          "local_used": 0,
                          "max": -1,
                          "min": 0,
                          "other_limit": 0,
                          "other_used": 0,
                          "resource": "vcpu"
                        }
                      ],
                      "service_id": "ecs"
                    }
                  ],
                  "status": "normal",
                  "type": "KVM"
                }
              ],
              "cloudInfraId": "FUSION_CLOUD_gr-region-cong",
              "clusters": [],
              "name": "OpenStack_gr-region-cong",
              "quotas": [
                {
                  "action": null,
                  "resources": [
                    {
                      "localLimit": -1,
                      "localUsed": 0,
                      "max": -1,
                      "min": 0,
                      "otherLimit": -1,
                      "otherUsed": 0,
                      "resource": "exclusive_app_count"
                    },
                    {
                      "localLimit": -1,
                      "localUsed": 0,
                      "max": -1,
                      "min": 0,
                      "otherLimit": -1,
                      "otherUsed": 0,
                      "resource": "exclusive_cluster_count"
                    }
                  ],
                  "serviceId": "dayu"
                }
              ],
              "status": "normal",
              "type": "FUSION_CLOUD"
            }
          ],
          "name": "{\"zh_cn\":\"GR slave region\",\"enUs\":\"GR slave region\"}",
          "regionId": "gr-region-cong",
          "status": null,
          "type": "private_cloud"
        }
      ],
      "status": false,
      "vdcId": "fd55cc21-860b-4dff-a0f1-146603e97c1f"
    }
  ],
  "tenantNum": 2
}
```

## Common Error Codes

No built-in error code data for this service.
