# UpdateHealthReportTemplate

Update a health report template using full update semantics. System preset templates cannot be updated.

- Service: DAS (DAS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/health-report-templates/{{template_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --template_id
    required    string    path    Health report template ID.
  --chapters_config.{*}.enabled
    required    boolean    body    Whether to enable this chapter. The BASIC_INFO chapter is always true.
  --template_name
    required    string    body    Template name.
  --chapters_config.{*}.sub_chapters.{*}
    optional    boolean    body    Sub-chapter configuration. The key is the sub-chapter code and the value is whether to enable it. Chapters without sub-chapters may omit this field.
  --description
    optional    string    body    Template description.
```

## Examples

1. Run `hcloud DAS UpdateHealthReportTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS UpdateHealthReportTemplate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "chapters_config": {
      "{*}": {
        "enabled": true,
        "sub_chapters": {
          "{*}": true
        }
      }
    },
    "description": "value",
    "template_name": "value"
  },
  "path": {
    "project_id": "value",
    "template_id": "value"
  }
}
```

```bash
hcloud DAS UpdateHealthReportTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
