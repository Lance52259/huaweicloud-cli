# ChangeTrainingExperiment

Updates the training experiment information based on the experiment ID.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/training-experiments/{{experiment_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --experiment_id
    required    string    path    Training experiment ID. Obtain the experiment ID when creating a training job.
  --description
    optional    string    body    Description of the training experiment.
  --name
    optional    string    body    Indicates the name of a training experiment.
```

## Examples

```bash
hcloud ModelArts ChangeTrainingExperiment --cli-profile=profileName --project_id=value --experiment_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    Indicates the name of a training experiment.
  description
    string    Description of the training experiment.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "description": "description",
  "name": "name"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
