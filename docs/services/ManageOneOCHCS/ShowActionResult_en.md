# ShowActionResult

Query Task Result of Diagnosis or Recovery.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/availability-operation/v1/operation/result/{{alarmSn}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud ManageOneOCHCS ShowActionResult --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowActionResult --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud ManageOneOCHCS ShowActionResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
