# StartActions

Asynchronously Execute Availability Diagnosis or Recovery Task.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/availability-operation/v1/operation/action`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --datas.[N].agentIp
    optional    string    body    Driver ID
  --datas.[N].applicationId
    optional    string    body    Application ID
  --datas.[N].instanceId
    optional    string    body    Instance ID
  --datas.[N].instanceIp
    optional    string    body    Node IP address
  --datas.[N].monitorType
    optional    string    body    Application type
  --datas.[N].nativeId
    optional    string    body    External ID of an instance
  --datas.[N].parent
    optional    string    body    Parent type
  --datas.[N].regionId
    optional    string    body    Region ID
```

## Examples

1. Run `hcloud ManageOneOCHCS StartActions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS StartActions --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "datas": [
      {
        "agentIp": "value",
        "applicationId": "value",
        "instanceId": "value",
        "instanceIp": "value",
        "monitorType": "value",
        "nativeId": "value",
        "parent": "value",
        "regionId": "value"
      }
    ]
  }
}
```

```bash
hcloud ManageOneOCHCS StartActions --cli-profile=profileName --cli-jsonInput=request.json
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
  "data": "success"
}
```

## Common Error Codes

No built-in error code data for this service.
