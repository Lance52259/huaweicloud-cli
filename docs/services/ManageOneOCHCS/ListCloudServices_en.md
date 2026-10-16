# ListCloudServices

Query cloud services,Only users under the op_service domain can use this interface.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/mosmservice/v1/services`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --pageNo
    optional    integer    query    page No.
  --pageSize
    optional    integer    query    page size
  --region
    optional    string    query    region
  --serviceType
    optional    string    query    Service type, which you can set to the service name, it is registered from the cloud service registration interface
```

## Examples

1. Run `hcloud ManageOneOCHCS ListCloudServices --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListCloudServices --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "pageNo": 1,
    "pageSize": 1,
    "region": "value",
    "serviceType": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ListCloudServices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "pageNo": 1,
  "pageSize": 1,
  "services": [
    {
      "alarmMatchKey": "",
      "alarmMatchKeyType": "",
      "category": "PublicService",
      "description": "",
      "name": "API_Gateway_kuaaz-zhu",
      "region": "C4CA4238A0B933828DCC509A6F75849B",
      "serviceId": "2701565273799472231",
      "serviceType": "API_Gateway"
    }
  ],
  "total": 6
}
```

## Common Error Codes

No built-in error code data for this service.
