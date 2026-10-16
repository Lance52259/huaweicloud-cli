# RegisterCloudService

Register a cloud service,Only users under the op_service domain can use this interface.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/mosmservice/v1/services`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud ManageOneOCHCS RegisterCloudService --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS RegisterCloudService --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud ManageOneOCHCS RegisterCloudService --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
