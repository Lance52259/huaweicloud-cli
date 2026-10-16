# ShowInstanceHealthReportConfig

Query the health report template configuration of an instance. If not configured, template_id and other fields are null, indicating the use of the full version template.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/health-report-config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud DAS ShowInstanceHealthReportConfig --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instance_id
    string    Instance ID.
  template_id
    integer    Associated template ID, null when not configured.
  template_name
    string    Associated template name, null when not configured.
  system
    boolean    Whether the associated template is a system preset template, null when not configured.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_id": "bcfa975193f1402fa11a6d4fd6baf5fbin01",
  "system": false,
  "template_id": 1001,
  "template_name": "Custom Lite Template"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
