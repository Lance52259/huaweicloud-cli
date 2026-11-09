# NotifyTrainingJobInformation

This API is used to report the training event to the service plane.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/training-jobs/{{training_job_id}}/tasks/{{task_id}}/reports/{{report_type}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --report_type
    required    string    path    **Definition**: Event reporting type.
    **Constraints**: N/A
    **Range**: **training-event**
    **Default Value**: N/A
  --task_id
    required    string    path    **Definition**: Name of a training job. You can obtain the value from the **status.tasks** field in the training job details.
    **Constraints**: For one node, the default is **worker-0**. For multiple nodes, it includes **worker-0**, **worker-1**, and so on.
    **Range**: N/A
    **Default Value**: N/A
  --training_job_id
    required    string    path    **Definition**: Training job ID. For details, see [Obtaining Training Jobs](ListTrainingJobs.xml).
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --type
    optional    string    body    Type of the reported event
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts NotifyTrainingJobInformation --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts NotifyTrainingJobInformation --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "type": "string"
  },
  "path": {
    "project_id": "value",
    "report_type": "value",
    "task_id": "value",
    "training_job_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts NotifyTrainingJobInformation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
