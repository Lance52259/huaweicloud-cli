# StartActions

Asynchronously Execute Availability Diagnosis or Recovery Task.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/availability-operation/v1/operation/action`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS StartActions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS StartActions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS StartActions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
