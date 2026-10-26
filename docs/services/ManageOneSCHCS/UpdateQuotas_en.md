# UpdateQuotas

Update tenant quotas.
This API only available for existing sites. It can be replaced by PUT /rest/vdc/v3.2/vdcs/{vdc_id}/quota. The value of vdc_id is the level-1 VDC ID in the domain.
call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://ip:port/rest/vdc-server/v3/domains/{domain_id}/quotas"
```
|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|90 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/vdc-server/v3/domains/{{domain_id}}/quotas`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    tenant id.
  --services.[N].quotas.[N].az_id
    required    string    body    AZ ID.
  --services.[N].quotas.[N].cloud_infra_id
    required    string    body    Cloud infra ID.
  --services.[N].quotas.[N].parent_id
    required    string    body    Parent resource ID.
  --services.[N].quotas.[N].quota_limit
    required    integer    body    Quota.
  --services.[N].quotas.[N].region_id
    required    string    body    Region ID.
  --services.[N].quotas.[N].resource_id
    required    string    body    Resource ID.
  --services.[N].service_id
    required    string    body    Service ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS UpdateQuotas --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateQuotas --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "services": [
      {
        "quotas": [
          {
            "az_id": "value",
            "cloud_infra_id": "value",
            "parent_id": "value",
            "quota_limit": 1,
            "region_id": "value",
            "resource_id": "value"
          }
        ],
        "service_id": "value"
      }
    ]
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS UpdateQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
