# ShowAutoSearchParamsAnalysis

This API is used to obtain the summary of hyperparameter sensitivity analysis results.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/autosearch-parameter-analysis`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --training_job_id
    required    string    path    Training job ID For details about how to obtain the value, see [Querying the Training Job List](ListTrainingJobs.xml).
```

## Examples

```bash
hcloud ModelArts ShowAutoSearchParamsAnalysis --cli-profile=profileName --project_id=value --training_job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  header.[N]
    array<string>    Field of a trial searched using hyperparameters.
  data.[N].[N]
    array<string>    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    [
      "batch_size",
      "0.2443/0.3867"
    ],
    [
      "learning_rate",
      "0.6992/0.4040"
    ]
  ],
  "header": [
    "parameters",
    "the mean/std of importance"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
