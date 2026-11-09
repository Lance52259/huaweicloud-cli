# PublishFtArtifacts

After a training job runs successfully, publish the generated model information to the asset center.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/training-jobs/{{training_job_id}}/ft-artifacts/publish`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts PublishFtArtifacts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts PublishFtArtifacts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "publish_artifacts": [
      {
        "artifact_id": "string",
        "asset_code": "asset_code",
        "asset_name": "Pangu-NLP-N2-32K-SFT-20250401220401",
        "asset_source_type": "preset",
        "asset_version": "v1",
        "description": "Final output model of N1 model fine-tuning",
        "is_ckpt": false,
        "publish_asset_type": "NEW_ASSET",
        "version_description": "Version description",
        "visibility": "string"
      }
    ],
    "workspace_id": "string"
  },
  "path": {
    "project_id": "value",
    "training_job_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts PublishFtArtifacts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
