# CreateCloudService

Creating Cloud Service Deployment Information.

**Interface SLA:**
Note: If the total number of created cloud service deployment information instances exceeds 100, the query fails if the API for querying cloud service deployment information is frequently called.

|SLA|Definition|
|-----|-----|
|Request success rate| ≥ 99.9%|
|Availability|Tier 1|
|Data consistency|Eventual consistency can be achieved. The duration of inconsistency is less than 1 minute.|
|Throughput|10 TPS|
|TP50 request latency|1000 ms|
|TP99.9 request latency|2000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/cmdb/v2/cloud-services`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --indexName
    required    string    body    Indicates the cloud service index.
  --version
    required    string    body    Indicates the cloud service version.
  --associatedCloudServiceIds.[N]
    optional    array<string>    body    Indicates the ID list of associated cloud service deployment information.
  --extendInfos.[N].key
    optional    string    body    Indicates the key.
  --extendInfos.[N].remark
    optional    string    body    Indicates the remark.
  --extendInfos.[N].value
    optional    string    body    Indicates the value.
  --isLocal
    optional    boolean    body    Whether is Local
  --name
    optional    string    body    Indicates the cloud service name.
  --nodeIds.[N]
    optional    array<string>    body    Indicates the deployment node ID list.
  --nodeNames.[N]
    optional    array<string>    body    Indicates the deployment node name list.
  --regionCode
    optional    string    body    Indicates the region Code.
  --regionId
    optional    string    body    Indicates the region ID.
  --systemLanguage
    optional    string    body    Indicates the user system language.
  --timezone
    optional    string    body    Indicates the cloud service time zone.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS CreateCloudService --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS CreateCloudService --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "associatedCloudServiceIds": [
      {}
    ],
    "extendInfos": [
      {
        "key": "value",
        "remark": "value",
        "value": "value"
      }
    ],
    "indexName": "value",
    "isLocal": true,
    "name": "value",
    "nodeIds": [
      {}
    ],
    "nodeNames": [
      {}
    ],
    "regionCode": "value",
    "regionId": "value",
    "systemLanguage": "value",
    "timezone": "value",
    "version": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS CreateCloudService --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "C726DF8E2E8446FDA17D6D3B7C495DFF"
}
```

## Common Error Codes

No built-in error code data for this service.
