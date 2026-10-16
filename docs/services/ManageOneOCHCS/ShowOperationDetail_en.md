# ShowOperationDetail

Viewing Operation Details.
|SLA Item|Definition|
|-----|-----|
|Request Success Rate| ≥99.9%|
|Availability|Tier 1|
|Data Consistency|Whether data is consistent (the inconsistency duration is shorter than 1 minute).|
|Throughput|60 times/minute|
|TP50 request delay|500 ms|
|TP99.9 request Delay|1000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/moautoops/v1/operations/{{operationId}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --operationId
    required    string    path    Indicates the operation ID.The maximum length is 64 characters.
  --version
    optional    integer    query    Built-in operation version. The maximum length is 32 characters.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowOperationDetail --cli-profile=profileName --operationId=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "description": null,
    "executeAccount": "root",
    "executeTimeout": 0,
    "id": "0F46116056654CFEB2496AFEC21D1B28",
    "inputParams": [
      {
        "datatype": null,
        "defaultValue": "",
        "fileName": null,
        "hide": false,
        "mandatory": false,
        "paramDesc": "adf",
        "paramId": 272,
        "paramName": "name",
        "paramType": "text",
        "validateRule": ""
      }
    ],
    "name": "helloword_py",
    "outputParams": [
      {
        "paramDesc": "1",
        "paramId": 371,
        "paramName": "name"
      }
    ],
    "resourceType": "host",
    "scriptContent": "print 'helloword'\nprint 123",
    "scriptLanaguage": "python",
    "status": "publish",
    "updateTime": 1535785658554,
    "updateUser": "wypautoops"
  }
]
```

## Common Error Codes

No built-in error code data for this service.
