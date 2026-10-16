# BatchDeleteTrainingJob

This API is used to remove multiple created training jobs from ModelArts at a time.
This API applies to the following scenario: When you need to centrally clean up multiple completed or unnecessary training jobs, you can use this API to batch delete them, avoiding calling the deletion API one by one. Before using this API, ensure that the training jobs to be deleted exist, belong to the same workspace, and you have the permission to delete training jobs. After the deletion is complete, the training jobs are permanently removed from the platform, and the related resources and configurations are also cleaned up. If the number of jobs to be deleted exceeds 100, a job does not exist, the jobs do not belong to the same workspace, or you do not have the operation permission, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/training-jobs/batch-delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --jobs.[N].kind
    required    string    body    **Definition**: Training job type.
    **Range**:
    - job
    - edge_job
    - mrs_job
    - hetero_job
    - autosearch_job
    - diag_job
    - visualization_job
    - federated_pool_job
  --jobs.[N].metadata.id
    required    string    body    **Definition**: Training job ID, in UUID format.
    **Constraints**: N/A
    **Range**: A combination of 32 letters, digits, and hyphens (-).
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts BatchDeleteTrainingJob --cli-profile=profileName --project_id=value --jobs.[N].kind=value --jobs.[N].metadata.id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
