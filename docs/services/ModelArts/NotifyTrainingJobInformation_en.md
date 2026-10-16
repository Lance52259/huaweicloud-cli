# NotifyTrainingJobInformation

This API is used to report the training event to the service plane.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/training-jobs/{{training_job_id}}/tasks/{{task_id}}/reports/{{report_type}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud ModelArts NotifyTrainingJobInformation --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts NotifyTrainingJobInformation --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "type": "value"
  },
  "path": {
    "project_id": "value",
    "report_type": "value",
    "task_id": "value",
    "training_job_id": "value"
  }
}
```

```bash
hcloud ModelArts NotifyTrainingJobInformation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
