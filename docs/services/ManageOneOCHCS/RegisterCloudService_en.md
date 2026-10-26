# RegisterCloudService

Register a cloud service,Only users under the op_service domain can use this interface.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/mosmservice/v1/services`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --category
    required    string    body    Indicates the service category.
  --name
    required    string    body    Indicates the service name.
  --region
    required    string    body    Indicates the region to which the service belongs.
  --serviceType
    required    string    body    Service type, which you can set to the service name.
  --alarmMatchKey
    optional    string    body    Indicates a matching field for reporting an alarm.
  --alarmMatchKeyType
    optional    string    body    Indicates the type of a matching field for reporting an alarm.
  --description
    optional    string    body    Indicates the service description.
  --serviceId
    optional    string    body    Indicates the service ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS RegisterCloudService --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS RegisterCloudService --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarmMatchKey": "value",
    "alarmMatchKeyType": "value",
    "category": "value",
    "description": "value",
    "name": "value",
    "region": "value",
    "serviceId": "value",
    "serviceType": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS RegisterCloudService --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": true,
  "serviceId": "6779263339521952138"
}
```

## Common Error Codes

No built-in error code data for this service.
