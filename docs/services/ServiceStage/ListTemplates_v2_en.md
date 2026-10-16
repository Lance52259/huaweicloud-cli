# ListTemplates

This API is used to obtain all supported built-in templates of application components.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cas/metadata/templates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud ServiceStage ListTemplates/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  templates
    array    Template list.
  templates.runtime
    string    -
  templates.source_repo_url
    string    Source code repository URL.
  templates.source_type
    string    Template type.
  templates.template_desc
    string    Template description.
  templates.template_name
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "templates": [
    {
      "runtime": "Php7",
      "source_repo_url": "swr.cn-north-1.myhuaweicloud.com/op_svc_cse/magento:2.2-int-1.0",
      "source_type": "Swr",
      "template_desc": "Magento e-commerce application",
      "template_name": "magento"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
