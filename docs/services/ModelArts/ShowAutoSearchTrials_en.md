# ShowAutoSearchTrials

This API is used to query all trails using hyperparameter search.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/autosearch-trials`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --training_job_id
    required    string    path    Training job ID For details about how to obtain the value, see [Querying the Training Job List](ListTrainingJobs.xml).
  --limit
    optional    integer    query    Number of returned data entries.
  --offset
    optional    integer    query    Offset of a data entry.
```

## Examples

```bash
hcloud ModelArts ShowAutoSearchTrials --cli-profile=profileName --project_id=value --training_job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of trials using the hyperparameter search.
  count
    integer    Number of hyperparameter search trials displayed on the current page.
  limit
    integer    Maximum number of hyperparameter search trials displayed on the current page.
  offset
    integer    Current page for all trials searched using hyperparameters.
  group_by
    string    Grouping mode.
  items.header.[N]
    array<string>    Fields of all trials searched using hyperparameters.
  items.data.[N].[N]
    array<string>    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 8,
  "group_by": "",
  "items": {
    "data": [
      [
        "0",
        "True",
        "314",
        {
          "batch_size": 32,
          "learning_rate": 0.05512301741232006,
          "param/batch_size": 32,
          "param/learning_rate": 0.05512301741232006,
          "trial_index": 0
        },
        "ae544174",
        "2",
        "19.477163314819336",
        "",
        "0.0625",
        "TERMINATED",
        "0.0625",
        "tensor(0.0754, device='cuda:0', requires_grad=True)",
        "0.0625"
      ],
      [
        "1",
        "True",
        "315",
        {
          "batch_size": 32,
          "learning_rate": 0.0785570955603036,
          "param/batch_size": 32,
          "param/learning_rate": 0.0785570955603036,
          "trial_index": 1
        },
        "ae548666",
        "2",
        "3.601897954940796",
        "",
        "0.0",
        "TERMINATED",
        "0.0",
        "tensor(0.0760, device='cuda:0', requires_grad=True)",
        "0.0"
      ],
      [
        "2",
        "True",
        "312",
        {
          "batch_size": 16,
          "learning_rate": 0.04015387428829642,
          "param/batch_size": 16,
          "param/learning_rate": 0.04015387428829642,
          "trial_index": 2
        },
        "ae54c0ea",
        "2",
        "3.5978384017944336",
        "",
        "0.1875",
        "TERMINATED",
        "0.1875",
        "tensor(0.1469, device='cuda:0', requires_grad=True)",
        "0.1875"
      ],
      [
        "3",
        "True",
        "313",
        {
          "batch_size": 32,
          "learning_rate": 0.0340820322164706,
          "param/batch_size": 32,
          "param/learning_rate": 0.0340820322164706,
          "trial_index": 3
        },
        "ae5503c0",
        "2",
        "3.641200304031372",
        "",
        "0.25",
        "TERMINATED",
        "0.25",
        "tensor(0.0716, device='cuda:0', requires_grad=True)",
        "0.25"
      ],
      [
        "4",
        "True",
        "470",
        {
          "batch_size": 32,
          "learning_rate": 0.03656488928171769,
          "param/batch_size": 32,
          "param/learning_rate": 0.03656488928171769,
          "trial_index": 4
        },
        "bef46590",
        "2",
        "3.6120550632476807",
        "",
        "0.09375",
        "TERMINATED",
        "0.09375",
        "tensor(0.0740, device='cuda:0', requires_grad=True)",
        "0.09375"
      ],
      [
        "5",
        "True",
        "499",
        {
          "batch_size": 32,
          "learning_rate": 0.008413169003970163,
          "param/batch_size": 32,
          "param/learning_rate": 0.008413169003970163,
          "trial_index": 5
        },
        "bef578f4",
        "2",
        "3.6379287242889404",
        "",
        "0.1875",
        "TERMINATED",
        "0.1875",
        "tensor(0.0723, device='cuda:0', requires_grad=True)",
        "0.1875"
      ],
      [
        "6",
        "True",
        "528",
        {
          "batch_size": 64,
          "learning_rate": 0.06297447200613912,
          "param/batch_size": 64,
          "param/learning_rate": 0.06297447200613912,
          "trial_index": 6
        },
        "bef5c584",
        "2",
        "3.711118221282959",
        "",
        "0.046875",
        "TERMINATED",
        "0.046875",
        "tensor(0.0381, device='cuda:0', requires_grad=True)",
        "0.046875"
      ],
      [
        "7",
        "True",
        "557",
        {
          "batch_size": 32,
          "learning_rate": 0.04426479392014276,
          "param/batch_size": 32,
          "param/learning_rate": 0.04426479392014276,
          "trial_index": 7
        },
        "bef60684",
        "2",
        "3.6971280574798584",
        "",
        "0.0625",
        "TERMINATED",
        "0.0625",
        "tensor(0.0778, device='cuda:0', requires_grad=True)",
        "0.0625"
      ]
    ],
    "header": [
      "",
      "done",
      "pid",
      "config",
      "trial_id",
      "training_iteration",
      "time_total_s",
      "worker_index",
      "reward_attr",
      "status",
      "acc",
      "loss",
      "best_reward"
    ]
  },
  "limit": 50,
  "offset": 0,
  "total": 8
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
