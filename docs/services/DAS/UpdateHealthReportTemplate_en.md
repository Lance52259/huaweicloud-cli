# UpdateHealthReportTemplate

Update a health report template using full update semantics. System preset templates cannot be updated.

- Service: DAS (DAS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/health-report-templates/{{template_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS UpdateHealthReportTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS UpdateHealthReportTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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
    "description": "string",
    "template_name": "string"
  },
  "path": {
    "project_id": "value",
    "template_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS UpdateHealthReportTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
