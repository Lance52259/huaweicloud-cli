# ShowAutoSearchPerTrial

This API is used to query information about a trial using hyperparameter search based on the **trial_id**.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/autosearch-trials/{{trial_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --training_job_id
    required    string    path    Training job ID For details about how to obtain the value, see [Querying the Training Job List](ListTrainingJobs.xml).
  --trial_id
    required    string    path    **trial_id** for hyperparameter search.
```

## Examples

```bash
hcloud ModelArts ShowAutoSearchPerTrial --cli-profile=profileName --project_id=value --training_job_id=value --trial_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
      "False",
      "314",
      "0.0625",
      "19.477163314819336",
      {
        "batch_size": 32,
        "learning_rate": 0.05512301741232006,
        "param/batch_size": 32,
        "param/learning_rate": 0.05512301741232006,
        "trial_index": 0
      },
      "0.0625",
      "tensor(0.0754, device='cuda:0', requires_grad=True)",
      "ae544174",
      "2",
      "0.0625"
    ],
    [
      "True",
      "314",
      "0.0625",
      "19.477163314819336",
      {
        "batch_size": 32,
        "learning_rate": 0.05512301741232006,
        "param/batch_size": 32,
        "param/learning_rate": 0.05512301741232006,
        "trial_index": 0
      },
      "0.0625",
      "tensor(0.0754, device='cuda:0', requires_grad=True)",
      "ae544174",
      "2",
      "0.0625"
    ]
  ],
  "header": [
    "done",
    "pid",
    "best_reward",
    "time_total_s",
    "config",
    "acc",
    "loss",
    "trial_id",
    "training_iteration",
    "reward_attr"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
