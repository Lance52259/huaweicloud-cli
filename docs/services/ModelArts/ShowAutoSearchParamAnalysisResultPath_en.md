# ShowAutoSearchParamAnalysisResultPath

This API is used to obtain the path for storing a hyperparameter sensitivity analysis image.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/autosearch-parameter-analysis/{{parameter_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --parameter_name
    required    string    path    Name of the search parameter.
  --training_job_id
    required    string    path    Training job ID For details about how to obtain the value, see [Querying the Training Job List](ListTrainingJobs.xml).
```

## Examples

```bash
hcloud ModelArts ShowAutoSearchParamAnalysisResultPath --cli-profile=profileName --project_id=value --parameter_name=value --training_job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  file_path
    string    Path for storing hyperparameter sensitivity analysis images.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "file_path": "/test-wrk/autosearch-test/output/log/hyperparameter-analysis/fanova/batch_size.png"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
