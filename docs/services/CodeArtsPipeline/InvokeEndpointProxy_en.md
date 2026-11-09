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
      "parameters": "{\"ak\":\"1111\",\"code\":null,\"state\":null,\"redirectURI\":null,\"sk\":null}",
      "scheme": "endpoint-auth-scheme-aksk"
    },
    "data": "{\"datasource\":{\"displayName\":\"Build task\",\"value\":\"2\",\"icon\":\"img/codeci.png\"},\"newdeploy_package_url\":{\"displayName\":\"\",\"value\":\"\"},\"faq_url\":\"https://support.huaweicloud.com/deployman_faq/deployman_faq_0014.html\",\"controller_enabled\":[{\"displayName\":\"Enabled\",\"value\":\"1\",\"checked\":true}],\"visibleRule\":\"{}\",\"codeci_task_no\":{\"displayName\":\"Latest\",\"value\":\"Latest\"}}",
    "datasource_name": "codeciBuildJobs",
    "endpoint_uuid": "",
    "is_inner": true,
    "module_id": "devcloud2018.innerendpoint.service_interfaces",
    "project_uuid": "55a5fc82bae34c0b92ef7744ab086905",
    "region_name": "cn-north-7",
    "url": ""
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
