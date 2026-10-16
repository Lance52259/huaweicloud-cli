# ShowHealthReportTemplate

Query detailed information of a specified health report template.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/health-report-templates/{{template_id}}`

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
```

## Examples

```bash
hcloud DAS ShowHealthReportTemplate --cli-profile=profileName --project_id=value --template_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  template_id
    integer    Template ID.
  template_name
    string    Template name.
  description
    string    Template description.
  system
    boolean    Whether it is a system preset template (true - system template, false - custom template).
  chapters_config.{*}.enabled
    boolean    Whether to enable this chapter.
  chapters_config.{*}.sub_chapters.{*}
    boolean    Sub-chapter configuration. The key is the sub-chapter code and the value is whether to enable it.
  create_at
    integer    Creation time (Unix timestamp), in milliseconds.
  update_at
    integer    Update time (Unix timestamp), in milliseconds.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "chapters_config": {
    "BASIC_INFO": {
      "enabled": true
    },
    "SLOW_SQL": {
      "enabled": true,
      "sub_chapters": {
        "AVG_QUERY_TIME": true,
        "EXECUTE_TIMES": true
      }
    }
  },
  "create_at": 1725000000000,
  "description": "Focus only on slow SQL and performance trends",
  "system": false,
  "template_id": 1001,
  "template_name": "Custom Lite Template",
  "update_at": 1725000000000
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
