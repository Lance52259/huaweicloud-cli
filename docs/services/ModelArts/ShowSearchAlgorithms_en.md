# ShowSearchAlgorithms

Obtain supported hyperparameter search algorithms.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/search-algorithms`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud ModelArts ShowSearchAlgorithms --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  search_algo_count
    integer    Number of hyperparameter search algorithms.
  search_algo_list.[N].name
    string    Hyperparameter search algorithm name.
  search_algo_list.[N].params.[N].key
    string    Hyperparameter search algorithm parameter name.
  search_algo_list.[N].params.[N].value
    string    Hyperparameter search algorithm parameter value.
  search_algo_list.[N].params.[N].type
    string    Hyperparameter search algorithm parameter type.
  search_algo_list.[N].description
    string    Description of a hyperparameter search algorithm.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "search_algo_count": 3,
  "search_algo_list": [
    {
      "description": "Hyperparameter search using Gaussian process.",
      "name": "bayes_opt_search",
      "params": [
        {
          "key": "kind",
          "type": "String",
          "value": "ucb"
        },
        {
          "key": "kappa",
          "type": "Float",
          "value": "2.5"
        },
        {
          "key": "xi",
          "type": "Float",
          "value": "0.0"
        },
        {
          "key": "num_samples",
          "type": "Integer",
          "value": "20"
        },
        {
          "key": "seed",
          "type": "Integer",
          "value": "1"
        }
      ]
    },
    {
      "description": "Hyperparameter search using the tree-structured Parzen estimator algorithm.",
      "name": "tpe_search",
      "params": [
        {
          "key": "gamma",
          "type": "Float",
          "value": "0.25"
        },
        {
          "key": "n_initial_points",
          "type": "Integer",
          "value": "20"
        },
        {
          "key": "num_samples",
          "type": "Integer",
          "value": "20"
        },
        {
          "key": "seed",
          "type": "Integer",
          "value": "1"
        }
      ]
    },
    {
      "description": "Hyperparameter search using simulated annealing algorithm.",
      "name": "anneal_search",
      "params": [
        {
          "key": "avg_best_idx",
          "type": "Float",
          "value": "2.0"
        },
        {
          "key": "shrink_coef",
          "type": "Float",
          "value": "0.1"
        },
        {
          "key": "num_samples",
          "type": "Integer",
          "value": "20"
        },
        {
          "key": "seed",
          "type": "Integer",
          "value": "1"
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
