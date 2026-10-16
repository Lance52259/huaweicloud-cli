# DeleteTrainingExperiment

This API is used to delete a created training experiment.
This API is used when you need to delete a specified training experiment when the training experiment is complete, the configuration is incorrect, or resources need to be cleared. Before using this API, ensure that the training experiment exists and you have the required permission. After the deletion, the training experiment is permanently removed, and related configurations and resources are cleared. If the training experiment does not exist or you do not have the required permission, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `DELETE /v2/{{project_id}}/training-experiments/{{experiment_id}}`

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
hcloud ModelArts DeleteTrainingExperiment --cli-profile=profileName --project_id=value --experiment_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
