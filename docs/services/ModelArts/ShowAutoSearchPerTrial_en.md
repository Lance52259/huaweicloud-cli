# ShowAutoSearchPerTrial

This API is used to query information about a trial using hyperparameter search based on the **trial_id**.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/autosearch-trials/{{trial_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud ModelArts ShowAutoSearchPerTrial --cli-profile=profileName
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
