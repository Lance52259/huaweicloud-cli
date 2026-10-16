# ShowActions

Querying Diagnosis or Recovery Related to Current Alarm.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/availability-operation/v1/operations`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --condition.[N].alarmCsn
    optional    string    body    Alarm CSN
  --condition.[N].alarmGroupId
    optional    string    body    Alarm group ID
  --condition.[N].alarmId
    optional    string    body    Alarm ID
  --condition.[N].alarmNewGroupId
    optional    string    body    Alarm New group ID
  --condition.[N].className
    optional    string    body    Resource type
  --condition.[N].resId
    optional    string    body    Resource ID
```

## Examples

1. Run `hcloud ManageOneOCHCS ShowActions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowActions --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "condition": [
      {
        "alarmCsn": "value",
        "alarmGroupId": "value",
        "alarmId": "value",
        "alarmNewGroupId": "value",
        "className": "value",
        "resId": "value"
      }
    ]
  }
}
```

```bash
hcloud ManageOneOCHCS ShowActions --cli-profile=profileName --cli-jsonInput=request.json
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
  "data": [
    {
      "actionList": [
        {
          "actionId": "ManageOne-diagnosis-MOCommonDriverService-ConnSelf",
          "actionParamsList": [
            {
              "paramDesc": "param Desc",
              "paramId": "param id",
              "paramName": "param key",
              "paramType": "param Type"
            },
            {
              "paramDesc": "param Desc",
              "paramId": "param id",
              "paramName": "param key",
              "paramType": "param Type"
            }
          ],
          "actionType": "com.huaweicloud.manageone.operations.diagnosis.script",
          "actionUuid": "764862755055583751",
          "alarmActionId": "3623885427391123282",
          "category": "diagnosis",
          "logicalRegionId": "9DF378EC69AA3CCF89F66709784C7E07",
          "name": "Check whether the service is normal.",
          "recoverySuggestions": "Restarting the MOFSPRMDriverService Microservice",
          "regionId": "mo-bigbeta",
          "riskTips": "Service unavailable"
        }
      ],
      "alarmCsn": "1600646",
      "resId": "451697ED10C530FBACE9327730FEDCFF"
    }
  ],
  "errorMsg": ""
}
```
### Error response example (HTTP 400)

```json
{
  "code": 200,
  "data": [],
  "errorMsg": "param error"
}
```

## Common Error Codes

No built-in error code data for this service.
