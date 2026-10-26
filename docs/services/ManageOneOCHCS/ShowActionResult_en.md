# ShowActionResult

Query Task Result of Diagnosis or Recovery.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/availability-operation/v1/operation/result/{{alarmSn}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --alarmSn
    required    string    path    -
  --actionId
    optional    string    query    actionId
  --alarmGroupId
    optional    string    query    alarmGroupId
  --alarmId
    optional    string    query    alarmId
  --className
    optional    string    query    className
  --logicalRegionId
    optional    string    query    logicalRegionId
  --pageNo
    optional    integer    query    -
  --pageSize
    optional    integer    query    -
  --resId
    optional    string    query    resId
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ShowActionResult --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowActionResult --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "alarmSn": "value"
  },
  "query": {
    "actionId": "value",
    "alarmGroupId": "value",
    "alarmId": "value",
    "className": "value",
    "logicalRegionId": "value",
    "pageNo": 1,
    "pageSize": 1,
    "resId": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ShowActionResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": 200,
  "data": {
    "alarmRecoveryActions": [],
    "filteredSize": 1,
    "lastExecutionTime": 1758006708386,
    "pageNo": 1,
    "pageSize": 10,
    "staticInfo": {
      "Normal": 1
    },
    "taskResults": [
      {
        "actionId": "actionId",
        "actionName": "action Name",
        "actionType": "action Type",
        "actionUuid": "actionUuid",
        "autoOpsTaskId": 0,
        "cloudServiceIndex": "cloudServiceIndex",
        "endTime": 1758006754989,
        "executeNodeClassName": "executeNodeClassName",
        "executeNodeIp": "executeNode Ip",
        "executeNodeName": "executeNodeName",
        "executeNodeResId": "executeNodeResId",
        "impact": "impact",
        "operationClassName": "operation ClassName",
        "operationClassNameI18n": "operationClassNameI18n",
        "operationObjectName": "operationObjectName",
        "operationObjectResId": "operation ObjectResId",
        "recoveryActions": [
          {
            "actionId": "actionId",
            "actionParams": [
              {
                "paramDesc": "param Desc",
                "paramId": "paramId",
                "paramName": "param key",
                "paramType": "param Type"
              }
            ],
            "actionType": "action Type",
            "actionUuid": "actionUuid",
            "logicalRegionId": "logicalRegionId",
            "name": "name",
            "recoverySuggestions": "",
            "regionId": "mo-bigbeta",
            "riskTips": "riskTips"
          }
        ],
        "recoverySuggestions": "recoverySuggestions",
        "result": "result",
        "resultDetail": "result Detail",
        "startTime": 1758006708372,
        "taskId": "2244"
      }
    ],
    "taskStatus": "finished",
    "totalSize": 1
  }
}
```

## Common Error Codes

No built-in error code data for this service.
