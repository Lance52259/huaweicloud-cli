# UpdateCloudServiceV3

This API is used to update cloud service deployment information V3 version. Support for adding and deleting services and microservices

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
- Request: `PUT /rest/cmdb/v3/cloud-services/{{id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --id
    required    string    path    Indicates the cloud service ID. Obtain this parameter by calling the interface for querying cloud service information.
  --version
    required    string    body    Indicates the cloud service version.
  --associatedCloudServiceIds.[N]
    optional    array<string>    body    Indicates the ID list of associated cloud service deployment information.
  --extendInfos.add.[N].key
    optional    string    body    Indicates the key.
  --extendInfos.add.[N].remark
    optional    string    body    Indicates the remark.
  --extendInfos.add.[N].value
    optional    string    body    Indicates the value.
  --extendInfos.delete.[N]
    optional    array<string>    body    Indicates the name of the extended parameter to be deleted.
  --isLocal
    optional    boolean    body    Whether is Local
  --isRollback
    optional    boolean    body    Whether user for rollback
  --name
    optional    string    body    Indicates the cloud service name.
  --nodeIds.[N]
    optional    array<string>    body    Indicates the deployment node ID list.
  --nodeNames.[N]
    optional    array<string>    body    Indicates the deployment node name list.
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

1. Run `hcloud ManageOneOCHCS UpdateCloudServiceV3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS UpdateCloudServiceV3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "associatedCloudServiceIds": [
      {}
    ],
    "extendInfos": {
      "add": [
        {
          "key": "value",
          "remark": "value",
          "value": "value"
        }
      ],
      "delete": [
        {}
      ]
    },
    "isLocal": true,
    "isRollback": true,
    "name": "value",
    "nodeIds": [
      {}
    ],
    "nodeNames": [
      {}
    ],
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
  },
  "path": {
    "id": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS UpdateCloudServiceV3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
