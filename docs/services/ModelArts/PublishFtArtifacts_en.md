# PublishFtArtifacts

After a training job runs successfully, publish the generated model information to the asset center.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/training-jobs/{{training_job_id}}/ft-artifacts/publish`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --training_job_id
    required    string    path    Training job ID For details about how to obtain the value, see [Querying the Training Job List](ListTrainingJobs.xml).
  --publish_artifacts.[N].artifact_id
    optional    string    body    Checkpoint ID, used when publishing a checkpoint
  --publish_artifacts.[N].asset_code
    optional    string    body    Select a model.
  --publish_artifacts.[N].asset_name
    optional    string    body    Asset name after model artifact publishing. Default: {source model name}-{training type}-{training time}
  --publish_artifacts.[N].asset_source_type
    optional    string    body    Asset source
  --publish_artifacts.[N].asset_version
    optional    string    body    Version number.
  --publish_artifacts.[N].description
    optional    string    body    Published asset description. The final output model of {task name}
  --publish_artifacts.[N].is_ckpt
    optional    boolean    body    Whether it is an intermediate artifact. false: model artifact, true: intermediate artifact
  --publish_artifacts.[N].publish_asset_type
    optional    string    body    Model publishing method
  --publish_artifacts.[N].version_description
    optional    string    body    Version description.
  --publish_artifacts.[N].visibility
    optional    string    body    Global visibility, used to control whether the asset is visible in the current workspace or all workspaces. Options: current|all.
  --workspace_id
    optional    string    body    Workspace ID
```

## Examples

1. Run `hcloud ModelArts PublishFtArtifacts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts PublishFtArtifacts --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "publish_artifacts": [
      {
        "artifact_id": "value",
        "asset_code": "value",
        "asset_name": "value",
        "asset_source_type": "value",
        "asset_version": "value",
        "description": "value",
        "is_ckpt": true,
        "publish_asset_type": "value",
        "version_description": "value",
        "visibility": "value"
      }
    ],
    "workspace_id": "value"
  },
  "path": {
    "project_id": "value",
    "training_job_id": "value"
  }
}
```

```bash
hcloud ModelArts PublishFtArtifacts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  model_id
    string    Model ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "model_id": "28f61af50fc9452aa0ed5ea25c3cc3d3"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "ModelArts.2755",
  "error_msg": "Job not found.",
  "error_solution": "Check whether the training job in the request is valid."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
