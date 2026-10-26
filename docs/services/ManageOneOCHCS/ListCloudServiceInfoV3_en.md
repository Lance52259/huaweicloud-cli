# ListCloudServiceInfoV3

This API is used to querying cloud service information.

**Interface SLA:**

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
- Request: `GET /rest/cmdb/v3/cloud-services`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --indexName
    required    string    query    Indicates the cloud service index.
  --name
    optional    string    query    Indicates the cloud service name.
  --regionId
    optional    string    query    Indicates the region ID. Obtain this parameter by calling the interface for querying region information.
  --version
    optional    string    query    Indicates the cloud service version.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ListCloudServiceInfoV3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListCloudServiceInfoV3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "indexName": "value",
    "name": "value",
    "regionId": "value",
    "version": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ListCloudServiceInfoV3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  associatedCloudServiceIds
    array    Indicates the ID list of associated cloud service deployment information.
  dataSource
    string    Indicates the data source.
  extendInfos
    array    Indicates the cloud service extension parameters.
  extendInfos.key
    string    Indicates the key.
  extendInfos.remark
    string    Indicates the remark.
  extendInfos.value
    string    Indicates the value.
  id
    string    Indicates the ID.
  indexName
    string    Indicates the cloud service index.
  isLocal
    boolean    Whether is Local
  isRollback
    boolean    Whether user for rollback
  name
    string    Indicates the cloud service name.
  needDeleteExtendInfos
    array    Indicates need delete the cloud service extension parameters.
  nodeIds
    array    Indicates the deployment node ID list.
  nodeNames
    array    Indicates the deployment node name list.
  regionCode
    string    Indicates the region Code.
  regionId
    string    Indicates the region ID.
  services
    array    It refers to the services included in the cloud service, which are mandatory fields when creating cloud service deployment information.
  services.components
    array    Cloud service components, which are mandatory fields when updating or creating cloud service deployment information.
  services.components.dataSource
    string    Indicates the data source.
  services.components.id
    string    microservice id. No need to pass
  services.components.indexName
    string    microservice index name.
  services.components.name
    string    microservice index name.
  services.components.nodeIds
    array    List of DeployNodes' IDs; when updating or creating cloud service deployment information, nodeNames and nodeIds cannot both be empty. At least one of them should be filled in.
  services.components.nodeNames
    array    The node name for microservice deployment supports regular expression matching. When updating or creating cloud service deployment information, neither nodeNames nor nodeIds can be empty simultaneously. At least one of them should be filled in.
  services.components.regionId
    string    Indicates the region ID.
  services.components.schemaNodeIds
    object    Schema associate with deploy node Ids
  services.components.schemaNodeIds.{*}
    object    -
  services.components.schemaNodeNames
    object    Schema associate with deploy node names
  services.components.schemaNodeNames.{*}
    object    -
  services.components.version
    string    microservice version.
  services.dataSource
    string    Indicates the data source.
  services.extendInfos
    array    Indicates the service extension parameters.
  services.extendInfos.key
    string    Indicates the key.
  services.extendInfos.remark
    string    Indicates the remark.
  services.extendInfos.value
    string    Indicates the value.
  services.id
    string    service id. No need to pass
  services.indexName
    string    service index name.
  services.name
    string    service name.
  services.regionId
    string    Indicates the region ID.
  services.version
    string    service version.
  systemLanguage
    string    Indicates the user system language.
  timezone
    string    Indicates the cloud service time zone.
  version
    string    Indicates the cloud service version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "associatedCloudServiceIds": [
      "string"
    ],
    "dataSource": "mannual",
    "extendInfos": [
      {
        "key": "string",
        "remark": "string",
        "value": "string"
      }
    ],
    "id": "string",
    "indexName": "string",
    "isLocal": true,
    "isRollback": true,
    "name": "string",
    "needDeleteExtendInfos": [
      "string"
    ],
    "nodeIds": [
      "string"
    ],
    "nodeNames": [
      "string"
    ],
    "regionCode": "string",
    "regionId": "string",
    "services": [
      {
        "components": [
          {
            "dataSource": "mannual",
            "id": "string",
            "indexName": "string",
            "name": "string",
            "nodeIds": [
              "string"
            ],
            "nodeNames": [
              "string"
            ],
            "regionId": "string",
            "schemaNodeIds": {
              "{*}": {}
            },
            "schemaNodeNames": {
              "{*}": {}
            },
            "version": "string"
          }
        ],
        "dataSource": "mannual",
        "extendInfos": [
          {
            "key": "string",
            "remark": "string",
            "value": "string"
          }
        ],
        "id": "string",
        "indexName": "string",
        "name": "string",
        "regionId": "string",
        "version": "string"
      }
    ],
    "systemLanguage": "zh_CN",
    "timezone": "string",
    "version": "string"
  }
]
```

## Common Error Codes

No built-in error code data for this service.
