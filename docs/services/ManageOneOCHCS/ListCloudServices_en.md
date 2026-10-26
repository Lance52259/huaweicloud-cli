# ListCloudServices

Query cloud services,Only users under the op_service domain can use this interface.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/mosmservice/v1/services`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ListCloudServices --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListCloudServices --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ListCloudServices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
