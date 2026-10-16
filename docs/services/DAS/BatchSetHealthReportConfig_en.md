# BatchSetHealthReportConfig

Batch set the health report template configuration for instances, used for batch inspection of instance groups. This is an instance-level configuration that will affect the daily report subscription content for instances.

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/health-report-configs/batch-set`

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
  --template_id
    required    string    body    Health report template ID.
```

## Examples

1. Run `hcloud DAS BatchSetHealthReportConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS BatchSetHealthReportConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "template_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS BatchSetHealthReportConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].instance_id
    string    Instance ID.
  results.[N].success
    boolean    Whether the setting was successful (true - success, false - failure).
  results.[N].error_msg
    string    Error message on failure, null on success.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "error_msg": null,
      "instance_id": "bcfa975193f1402fa11a6d4fd6baf5fbin01",
      "success": true
    },
    {
      "error_msg": "Instance does not exist or no permission",
      "instance_id": "ccfa975193f1402fa11a6d4fd6baf5fbin01",
      "success": false
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
