# ListComponentTemplates

This API is used to query the plugin configuration template list during workflow configuration.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/components/template`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
  --limit
    optional    integer    query    **Definition**
    Data volume.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Offset.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --search_value
    optional    string    query    Name of the plugin configuration template.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListComponentTemplates/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListComponentTemplates/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "search_value": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListComponentTemplates/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    **Definition**
    Response code.
    **Constraints**
    N/A
  total
    integer    **Definition**
    Total data records.
    **Constraints**
    N/A
  size
    integer    **Definition**
    Current page size.
    **Constraints**
    N/A
  page
    integer    **Definition**
    Current page number.
    **Constraints**
    N/A
  message
    string    **Definition**
    Error message in the response.
    **Constraints**
    N/A
  success
    boolean    **Definition**
    Whether the response is successful.
    **Constraints**
    N/A
  request_id
    string    **Definition**
    Request ID.
    **Constraints**
    N/A
  data.[N].id
    string    Template ID.
  data.[N].component_id
    string    Plugin ID.
  data.[N].template_name
    string    Name of the plugin configuration template.
  data.[N].task_config
    string    Plugin action configuration content.
  data.[N].create_time
    string    Creation time.
  data.[N].update_time
    string    Update time.
  data.[N].project_id
    string    Project ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": [
    {
      "component_id": "ad93ecc6-1723-4c2c-9976-9eb0182c2d18",
      "create_time": "2025-08-26T18:53:27.566Z+0800",
      "id": "5d4157f4-4811-430c-9d69-25f3137cbc80",
      "project_id": "15645222e8744afa985c93dab6341da6",
      "task_config": "{\"action\":\"queryEs\",\"input\":{}}",
      "template_name": "demo_template",
      "update_time": "2025-08-26T18:53:27.566Z+0800"
    }
  ],
  "message": "message",
  "page": 1,
  "request_id": "xxxxxx",
  "size": 1,
  "success": true,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
