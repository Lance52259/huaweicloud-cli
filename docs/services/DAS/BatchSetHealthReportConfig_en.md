# BatchSetHealthReportConfig

Batch set the health report template configuration for instances, used for batch inspection of instance groups. This is an instance-level configuration that will affect the daily report subscription content for instances.

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/health-report-configs/batch-set`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS BatchSetHealthReportConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS BatchSetHealthReportConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "template_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS BatchSetHealthReportConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
