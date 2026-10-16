# ShowAutoSearchYamlTemplateContent

This API is used to obtain the content of the YAML template of an auto search job.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-jobs/autosearch/yaml-templates/{{algorithm_type}}/{{algorithm_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --algorithm_name
    required    string    path    Name of the search algorithm.
  --algorithm_type
    required    string    path    Type of the search algorithm.
```

## Examples

```bash
hcloud ModelArts ShowAutoSearchYamlTemplateContent --cli-profile=profileName --project_id=value --algorithm_name=value --algorithm_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  file_name
    string    YAML file name.
  content
    string    YAML file content.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "content": "general:\n  instance_per_trial: 1\n  gpu_per_instance: 1\n  cpu_per_instance: 1\n\nsearch_space:\n  - params:   # only support continuous params\n    - type: continuous_param\n      name : lr\n      start: 0.001\n      stop: 0.1\n\nsearch_algorithm:\n  type: bayes_opt_search\n  max_concurrent: 4\n  reward_attr: accuracy\n  num_samples: 8\n  kind : ucb\n  save_model_count : 3\n  mode: max\n\nscheduler:\n  type: FIFOScheduler",
  "file_name": "Bayes.yaml"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
