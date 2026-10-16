# ListHealthReportConfigs

Batch query the health report template configuration of instances, used to view the template configuration of instances in a group during batch inspection scenarios.

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/health-report-configs/batch-query`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_ids.[N]
    required    array<string>    body    Instance ID list, maximum 100 entries.
```

## Examples

1. Run `hcloud DAS ListHealthReportConfigs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListHealthReportConfigs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "instance_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ListHealthReportConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  configs.[N].instance_id
    string    Instance ID.
  configs.[N].template_id
    integer    Associated template ID, null when not configured.
  configs.[N].template_name
    string    Associated template name, null when not configured.
  configs.[N].system
    boolean    Whether the associated template is a system preset template, null when not configured.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configs": [
    {
      "instance_id": "bcfa975193f1402fa11a6d4fd6baf5fbin01",
      "system": false,
      "template_id": 1001,
      "template_name": "Custom Lite Template"
    },
    {
      "instance_id": "ccfa975193f1402fa11a6d4fd6baf5fbin01",
      "system": null,
      "template_id": null,
      "template_name": null
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
