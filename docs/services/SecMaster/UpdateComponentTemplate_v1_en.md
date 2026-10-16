# UpdateComponentTemplate

This API is used to update a plugin configuration template during workflow configuration.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/components/template/{{template_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --template_id
    required    string    path    ID of the plugin configuration template.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
  --component_id
    required    string    body    Plugin ID.
  --task_config
    required    string    body    Plugin action configuration content.
  --template_name
    required    string    body    Plugin template name.
```

## Examples

1. Run `hcloud SecMaster UpdateComponentTemplate/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateComponentTemplate/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "component_id": "value",
    "task_config": "value",
    "template_name": "value"
  },
  "path": {
    "project_id": "value",
    "template_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster UpdateComponentTemplate/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Error message.
  success
    boolean    Request status.
  request_id
    string    Request ID.
  data.id
    string    Template ID.
  data.component_id
    string    Plugin ID.
  data.template_name
    string    Name of the plugin configuration template.
  data.task_config
    string    Plugin action configuration content.
  data.create_time
    string    Creation time.
  data.update_time
    string    Update time.
  data.project_id
    string    Project ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": {
    "component_id": "ad93ecc6-1723-4c2c-9976-9eb0182c2d18",
    "create_time": "2025-08-26T18:53:27.566Z+0800",
    "id": "5d4157f4-4811-430c-9d69-25f3137cbc80",
    "project_id": "15645222e8744afa985c93dab6341da6",
    "task_config": "{\"action\":\"queryEs\",\"input\":{}}",
    "template_name": "demo_template",
    "update_time": "2025-08-26T18:53:27.566Z+0800"
  },
  "message": "message",
  "request_id": "xxxxxx",
  "success": true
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
