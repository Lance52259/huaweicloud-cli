# CreateRemoteInspectionTasks

Creating a Remote Health Check Task

  |SLA Item|Definition|
  |-----|-----|
  |Request Success Rate|≥99%|
  |Availability|Tier 1|
  |Data Consistency|Eventually consistent, inconsistent duration < 1min|
  |Throughput|150 times/minute|
  |TP50 Request Delay|500 ms|
  |TP99.9 Request Delay|1000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /oc/fusioncare/v1/tasks`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --deviceId
    required    string    body    Device ID. Its value is obtained from the id field contained in the sample response of the API "Querying the list of resource devices" in "Automatic OM."  The API URI is /rest/moautoops/v1/resource-types/{resourceType}/devices.
  --items
    required    string    body    Check item set. Its value is a JSON character string. key indicates the check item ID obtained from a task created on FusionCare. value indicates the remoteCmd field of the check item obtained from the FusionCare inspection package by running a script, for example, {\"1103\":\"preinspect_remote.sh\",\"1104\":\"preinspect_remote.sh\"}.
  --method
    required    string    body    There are two script execution modes:
    * python
    * shell
  --serviceName
    required    string    body    Service name. Its value can be obtained from the Category column under System Configuration > Package Management on FusionCare.
  --version
    optional    string    body    version message
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS CreateRemoteInspectionTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS CreateRemoteInspectionTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "deviceId": "value",
    "items": "value",
    "method": "value",
    "serviceName": "value",
    "version": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS CreateRemoteInspectionTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "F68B65CF79A7397080DEFA90FCC2336C",
  "message": "success",
  "resultCode": "00000000"
}
```

## Common Error Codes

No built-in error code data for this service.
