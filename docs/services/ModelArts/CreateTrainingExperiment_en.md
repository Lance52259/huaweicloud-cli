# CreateTrainingExperiment

This API is used to create an experiment category on ModelArts.
This API is used when you need to add the training job to an experiment category for easy management. Use this API when there are multiple task versions. Before using this API, ensure that you have logged in to ModelArts and have the permission to create training experiments. After the creation is complete, the system returns the details of the training experiment, including the experiment ID and the total number of training jobs in the experiment. If you do not have the permission to perform operations, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/training-experiments`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --metadata.name
    required    string    body    **Definition**: Experiment name.
    **Constraints**: The value can contain at most 64 characters. Special characters are not allowed.
    **Range**: N/A
    **Default Value**: N/A
  --metadata.description
    optional    string    body    **Definition**: Description.
    **Constraints**: The value can contain at most 256 characters. Special characters are not allowed.
    **Range**: N/A
    **Default Value**: N/A
  --metadata.workspace_id
    optional    string    body    **Definition**: Workspace ID.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: **0**
```

## Examples

```bash
hcloud ModelArts CreateTrainingExperiment --cli-profile=profileName --project_id=value --metadata.name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  metadata.name
    string    **Definition**: Experiment name.
    **Range**: N/A
  metadata.description
    string    **Definition**: Description.
    **Range**: N/A
  metadata.workspace_id
    string    **Definition**: Workspace ID.
    **Range**: N/A
  metadata.create_time
    integer    **Definition**: Creation time.
    **Range**: N/A
  metadata.update_time
    integer    **Definition**: Update time.
    **Range**: N/A
  metadata.id
    string    **Definition**: Experiment ID.
    **Range**: N/A
  statistic.job_count
    integer    **Definition**: Total number of training jobs in the current experiment.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "metadata": {
    "create_time": 1731552542622,
    "description": "demo",
    "id": "6ccc15e6-8a81-4d8e-8bee-53401d850639",
    "name": "test",
    "update_time": 1731552542000,
    "workspace_id": "0"
  },
  "statistic": {
    "job_count": 0
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
