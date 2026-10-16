# ShowAppTemplate

This API is used to query details about an application template.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/application/templates/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    Application template ID.
```

## Examples

```bash
hcloud FunctionGraph ShowAppTemplate --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    Template name.
  description
    string    Template description.
  runtime
    string    Template runtime.
  category
    string    Template application scenarios.
  params
    string    Template parameters.
  image
    string    Template image file (Base64-encoded).
  deploy_count
    integer    Number of template deployment times.
  version
    integer    Template version.
  template_guide
    string    Template guide.
  create_time
    integer    Template creation time.
  update_time
    integer    Template update time.
  resources.[N].resource_name
    string    Resource name.
  resources.[N].icon
    string    Icon file (Base64-encoded).
  resources.[N].href
    string    Hyperlink.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "category": "AI",
  "create_time": 1699328406899,
  "deploy_count": 0,
  "description": "AI Drawing",
  "image": "iVBORw0KGgxxxxxx",
  "name": "AI Drawing Stable-Diffusion",
  "params": "",
  "resources": [
    {
      "href": "/console/?region=%s\u0026locale=zh-cn#/obs/manage/%s/object/list",
      "icon": "iVBORw0KGgoAAAANSUhEUgAAAGAAAABgCAYAAADixxxx",
      "resource_name": "Object Storage Service (OBS)"
    }
  ],
  "runtime": "http",
  "template_guide": "Stable Diffusion AI Drawing...",
  "update_time": 1699328406899,
  "version": 20231103
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
