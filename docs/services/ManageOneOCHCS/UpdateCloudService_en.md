# UpdateCloudService

This API is used to update cloud service deployment information.

This API is called to update cloud service deployment information after the cloud service version is upgraded.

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
- Request: `PUT /rest/cmdb/v2/cloud-services/{{id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --id
    required    string    path    Indicates the cloud service ID. Obtain this parameter by calling the interface for querying cloud service information.
  --associatedCloudServiceIds.add.[N]
    optional    array<string>    body    Indicates the associated cloud service to be added.
  --associatedCloudServiceIds.delete.[N]
    optional    array<string>    body    Indicates the associated cloud service to be deleted.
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
  --name
    optional    string    body    Indicates the cloud service name.
  --nodeIds.add.[N]
    optional    array<string>    body    Indicates the ID list of the deployment node to be added.
  --nodeIds.delete.[N]
    optional    array<string>    body    Indicates the ID list of the deployment node to be deleted.
  --systemLanguage
    optional    string    body    Indicates the user system language.
  --timezone
    optional    string    body    Indicates the cloud service time zone.
  --version
    optional    string    body    Indicates the cloud service version.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS UpdateCloudService --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS UpdateCloudService --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "associatedCloudServiceIds": {
      "add": [
        {}
      ],
      "delete": [
        {}
      ]
    },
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
    "name": "value",
    "nodeIds": {
      "add": [
        {}
      ],
      "delete": [
        {}
      ]
    },
    "systemLanguage": "value",
    "timezone": "value",
    "version": "value"
  },
  "path": {
    "id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS UpdateCloudService --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
