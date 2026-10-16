# CreateSaveImageJob

This API is used to create an image saving task of a training job.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/training-jobs/{{training_job_id}}/tasks/{{task_id}}/save-image-job`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    Name of a training job. You can obtain the value from the **status.tasks** field in the training job details.
  --training_job_id
    required    string    path    Training job ID For details about how to obtain the value, see [Querying the Training Job List](ListTrainingJobs.xml).
  --name
    required    string    body    Image name, which can contain a maximum of 512 characters, including lowercase letters, digits, hyphens (-), underscores (_), and periods (.)
  --namespace
    required    string    body    Organization to which the image belongs. You can create and view an organization on the **Organization Management** page of the SWR console.
  --tag
    required    string    body    Image tag, which can contain a maximum of 64 characters, including letters, digits, hyphens (-), underscores (_), and periods (.)
  --description
    optional    string    body    Image description with a maximum of 512 characters
```

## Examples

1. Run `hcloud ModelArts CreateSaveImageJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CreateSaveImageJob --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "namespace": "value",
    "tag": "value"
  },
  "path": {
    "project_id": "value",
    "task_id": "value",
    "training_job_id": "value"
  }
}
```

```bash
hcloud ModelArts CreateSaveImageJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  name
    string    Image name, which can contain a maximum of 512 characters, including lowercase letters, digits, hyphens (-), underscores (_), and periods (.)
  namespace
    string    Organization to which the image belongs. You can create and view an organization on the **Organization Management** page of the SWR console.
  tag
    string    Image tag, which can contain a maximum of 64 characters, including letters, digits, hyphens (-), underscores (_), and periods (.)
  description
    string    Image description with a maximum of 512 characters
  status
    string    Indicates the image status. The options are as follows:
    - INIT: initialization.
    - CREATE: The image is being saved. In this case, the training job is unavailable.
    - CREATE_FAILED: Failed to save the image.
    - ACTIVE: The image is saved successfully. You can view the saved image on the SWR console and create a training job based on the saved image.
  message
    string    Specifies the time when the image is created, in UTC milliseconds.
  create_time
    integer    During image saving, the build information is displayed.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "create_time": 1686718209968,
  "description": "hello world!",
  "message": "building",
  "name": "imagesave",
  "namespace": "dev",
  "status": "ACTIVE",
  "tag": 0.1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
