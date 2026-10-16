# ShowTrainingExperimentDetails

This API is used to query the details about a training experiment.
This API is used when you need to view the details about a training experiment, such as the experiment name, description, and creation time. Before using this API, ensure that the training experiment exists and you have the permission to view experiments. After the query, the details about the training experiment are returned, including the experiment ID, name, description, and creation time. If the training experiment does not exist or you do not have the required permission, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-experiments/{{experiment_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --experiment_id
    required    string    path    **Definition**: Experiment ID. The ID is automatically generated and returned when a training experiment is created.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts ShowTrainingExperimentDetails --cli-profile=profileName --project_id=value --experiment_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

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

### Successful response example (HTTP 200)

```json
{
  "metadata": {
    "create_time": 1757324482712,
    "description": "123-20250908194431",
    "id": "653fce34-55b6-41db-99d4-1bdd9decd46b",
    "name": "zhangkaili-test",
    "update_time": 1757925870000,
    "workspace_id": "0"
  },
  "statistic": {
    "job_count": 8
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
