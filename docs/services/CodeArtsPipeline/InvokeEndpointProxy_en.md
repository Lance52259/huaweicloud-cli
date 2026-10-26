# InvokeEndpointProxy

Proxy call to external service interface.

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v1/serviceconnection/endpointproxy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --authorization.parameters
    optional    object    body    **Definition:**
    Authentication parameter.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --authorization.scheme
    optional    string    body    **Definition:**
    Authentication mode.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --data
    optional    object    body    -
  --datasource_name
    optional    string    body    Datasource name
  --endpoint_uuid
    optional    string    body    Endpoint UUID
  --is_inner
    optional    boolean    body    -
  --module_id
    optional    string    body    Module ID
  --project_uuid
    optional    string    body    Project UUID
  --region_name
    optional    string    body    Region name
  --url
    optional    string    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline InvokeEndpointProxy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline InvokeEndpointProxy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "authorization": {
      "parameters": "value",
      "scheme": "value"
    },
    "data": "value",
    "datasource_name": "value",
    "endpoint_uuid": "value",
    "is_inner": true,
    "module_id": "value",
    "project_uuid": "value",
    "region_name": "value",
    "url": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline InvokeEndpointProxy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "id": "5bf0e61e801b4ca89e6835842f34e489",
      "jobName": "cloudbuild-1567736983439-93"
    },
    {
      "id": "158144ec7c514d1ea693cea23aa30438",
      "jobName": "cloudbuild-1565063593004-76"
    },
    {
      "id": "6e098978c35b4359ba4a1180a8e62ce6",
      "jobName": "sdfsdfsdfsdfsf"
    },
    {
      "id": "0c022e6a6ddf4e3ea6b38b0a5b0b16c2",
      "jobName": "cloudbuild-1563500084047-95"
    }
  ],
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
