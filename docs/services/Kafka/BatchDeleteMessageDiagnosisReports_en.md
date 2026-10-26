# BatchDeleteMessageDiagnosisReports

This API is used to delete message stack diagnosis reports in batches.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/kafka/instances/{{instance_id}}/message-diagnosis-tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --report_id_list.[N]
    required    array<string>    body    IDs of reports to be deleted.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka BatchDeleteMessageDiagnosisReports --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka BatchDeleteMessageDiagnosisReports --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka BatchDeleteMessageDiagnosisReports --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
