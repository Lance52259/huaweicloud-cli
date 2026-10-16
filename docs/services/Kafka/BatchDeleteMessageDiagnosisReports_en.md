# BatchDeleteMessageDiagnosisReports

This API is used to delete message stack diagnosis reports in batches.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/kafka/instances/{{instance_id}}/message-diagnosis-tasks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --report_id_list.[N]
    required    array<string>    body    IDs of reports to be deleted.
```

## Examples

1. Run `hcloud Kafka BatchDeleteMessageDiagnosisReports --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka BatchDeleteMessageDiagnosisReports --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "report_id_list": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Kafka BatchDeleteMessageDiagnosisReports --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].success
    boolean    Report deletion report.
  results.[N].id
    string    Report ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "id": "0e35a9f4-e75d-4fd6-b230-280860f666f7",
      "success": true
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
