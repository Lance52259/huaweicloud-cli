# ShowActions

Querying Diagnosis or Recovery Related to Current Alarm.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/availability-operation/v1/operations`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ShowActions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowActions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ShowActions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
