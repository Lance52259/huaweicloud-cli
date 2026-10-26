# CreateCloudServiceV3

Creating Cloud Service Deployment Information V3 version. supporte specify service and microservcie. supporte service extend infos. supporte add regionId for service and microservcie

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
- Request: `POST /rest/cmdb/v3/cloud-services`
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
  --dataSource
    optional    string    body    Indicates the data source.
  --extendInfos.[N].key
    optional    string    body    Indicates the key.
  --extendInfos.[N].remark
    optional    string    body    Indicates the remark.
  --extendInfos.[N].value
    optional    string    body    Indicates the value.
  --id
    optional    string    body    Indicates the ID.
  --isLocal
    optional    boolean    body    Whether is Local
  --isRollback
    optional    boolean    body    Whether user for rollback
  --name
    optional    string    body    Indicates the cloud service name.
  --needDeleteExtendInfos.[N]
    optional    array<string>    body    Indicates need delete the cloud service extension parameters.
  --nodeIds.[N]
    optional    array<string>    body    Indicates the deployment node ID list.
  --nodeNames.[N]
    optional    array<string>    body    Indicates the deployment node name list.
  --regionCode
    optional    string    body    Indicates the region Code.
  --regionId
    optional    string    body    Indicates the region ID.
  --services.[N].components.[N].dataSource
    optional    string    body    Indicates the data source.
  --services.[N].components.[N].id
    optional    string    body    microservice id. No need to pass
  --services.[N].components.[N].indexName
    optional    string    body    microservice index name.
  --services.[N].components.[N].name
    optional    string    body    microservice index name.
  --services.[N].components.[N].nodeIds.[N]
    optional    array<string>    body    List of DeployNodes' IDs; when updating or creating cloud service deployment information, nodeNames and nodeIds cannot both be empty. At least one of them should be filled in.
  --services.[N].components.[N].nodeNames.[N]
    optional    array<string>    body    The node name for microservice deployment supports regular expression matching. When updating or creating cloud service deployment information, neither nodeNames nor nodeIds can be empty simultaneously. At least one of them should be filled in.
  --services.[N].components.[N].regionId
    optional    string    body    Indicates the region ID.
  --services.[N].components.[N].schemaNodeIds.{*}
    optional    object    body    Schema associate with deploy node Ids
  --services.[N].components.[N].schemaNodeNames.{*}
    optional    object    body    Schema associate with deploy node names
  --services.[N].components.[N].version
    optional    string    body    microservice version.
  --services.[N].dataSource
    optional    string    body    Indicates the data source.
  --services.[N].extendInfos.[N].key
    optional    string    body    Indicates the key.
  --services.[N].extendInfos.[N].remark
    optional    string    body    Indicates the remark.
  --services.[N].extendInfos.[N].value
    optional    string    body    Indicates the value.
  --services.[N].id
    optional    string    body    service id. No need to pass
  --services.[N].indexName
    optional    string    body    service index name.
  --services.[N].name
    optional    string    body    service name.
  --services.[N].regionId
    optional    string    body    Indicates the region ID.
  --services.[N].version
    optional    string    body    service version.
  --systemLanguage
    optional    string    body    Indicates the user system language.
  --timezone
    optional    string    body    Indicates the cloud service time zone.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS CreateCloudServiceV3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS CreateCloudServiceV3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "associatedCloudServiceIds": [
      {}
    ],
    "dataSource": "value",
    "extendInfos": [
      {
        "key": "value",
        "remark": "value",
        "value": "value"
      }
    ],
    "id": "value",
    "indexName": "value",
    "isLocal": true,
    "isRollback": true,
    "name": "value",
    "needDeleteExtendInfos": [
      {}
    ],
    "nodeIds": [
      {}
    ],
    "nodeNames": [
      {}
    ],
    "regionCode": "value",
    "regionId": "value",
    "services": [
      {
        "components": [
          {
            "dataSource": "value",
            "id": "value",
            "indexName": "value",
            "name": "value",
            "nodeIds": [
              {}
            ],
            "nodeNames": [
              {}
            ],
            "regionId": "value",
            "schemaNodeIds": {
              "{*}": "value"
            },
            "schemaNodeNames": {
              "{*}": "value"
            },
            "version": "value"
          }
        ],
        "dataSource": "value",
        "extendInfos": [
          {
            "key": "value",
            "remark": "value",
            "value": "value"
          }
        ],
        "id": "value",
        "indexName": "value",
        "name": "value",
        "regionId": "value",
        "version": "value"
      }
    ],
    "systemLanguage": "value",
    "timezone": "value",
    "version": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS CreateCloudServiceV3 --cli-profile=profileName --cli-jsonInput=request.json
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
