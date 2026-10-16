# ShowAlgorithmByUuid

This API is used to query a specified algorithm based on the algorithm ID.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/algorithms/{{algorithm_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --algorithm_id
    required    string    path    Algorithm ID.
```

## Examples

```bash
hcloud ModelArts ShowAlgorithmByUuid --cli-profile=profileName --project_id=value --algorithm_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  metadata.id
    string    **Definition**: Algorithm ID. You do not need to set this parameter when creating an algorithm.
    **Range**: N/A
  metadata.name
    string    Algorithm name. The value must contain 1 to 64 characters consisting of only digits, letters, underscores (_), and hyphens (-).
  metadata.description
    string    Description of the algorithm. The value is a string of [0, 256] characters. The default value is NULL.
  metadata.workspace_id
    string    Workspace where a specified algorithm is located. The default value is **0**. The value 0 indicates the default workspace.
  metadata.ai_project
    string    AI project to which a specified algorithm belongs. The default value is **default-ai-project**. The AI project has been brought offline. Ignore it.
  metadata.user_name
    string    Username.
  metadata.domain_id
    string    Domain ID of a user.
  metadata.source
    string    Algorithm source.
  metadata.api_version
    string    Algorithm API version, which identifies the old and new ones.
  metadata.is_valid
    boolean    **Definition**: Algorithm availability.
    **Range**
    - **true**: available
    - **false**: unavailable
  metadata.state
    string    Algorithm state.
  metadata.tags.[N].{*}
    string    -
  metadata.attr_list.[N]
    array<string>    Algorithm attribute list.
  metadata.version_num
    integer    Number of algorithm versions. The default value is **0**.
  metadata.size
    integer    Algorithm size.
  metadata.create_time
    integer    Timestamp when the algorithm is created.
  metadata.update_time
    integer    Timestamp when the algorithm is updated.
  job_config.code_dir
    string    Algorithm code directory, for example, **/usr/app/**. This parameter must be used together with **boot_file**.
  job_config.boot_file
    string    Code boot file of the algorithm, which must be stored in the code directory, for example, **/usr/app/boot.py**. This parameter must be used with **code_dir**.
  job_config.command
    string    Container startup command of a custom image algorithm.
  job_config.parameters.[N].name
    string    Parameter name.
  job_config.parameters.[N].value
    string    Parameter value.
  job_config.parameters.[N].description
    string    Parameter description.
  job_config.parameters.[N].constraint.type
    string    Parameter type.
  job_config.parameters.[N].constraint.editable
    boolean    Whether the parameter is editable.
  job_config.parameters.[N].constraint.required
    boolean    Whether the parameter is mandatory.
  job_config.parameters.[N].constraint.sensitive
    boolean    Whether the parameter is sensitive This function is not implemented currently.
  job_config.parameters.[N].constraint.valid_type
    string    Valid type.
  job_config.parameters.[N].constraint.valid_range.[N]
    array<string>    Valid range.
  job_config.parameters.[N].i18n_description.language
    string    International language[. The options are as follows:
    - zh-cn (Chinese)
    - En-us] (tag:hc,hk)
  job_config.parameters.[N].i18n_description.description
    string    Description of an international language.
  job_config.inputs.[N].name
    string    Name of the data input channel.
  job_config.inputs.[N].description
    string    Description of the data input channel.
  job_config.inputs.[N].remote_constraints.[N].data_type
    string    Data input type, including the data storage location and dataset.
  job_config.inputs.[N].remote_constraints.[N].attributes.[N].{*}
    string    -
  job_config.outputs.[N].name
    string    Name of the data output channel.
  job_config.outputs.[N].description
    string    Description of the data output channel.
  job_config.engine.engine_id
    string    Engine ID selected for an algorithm.
  job_config.engine.engine_name
    string    Engine version name selected for an algorithm. If **engine_id** is specified, leave this parameter blank.
  job_config.engine.engine_version
    string    Engine version name selected for an algorithm. If **engine_id** is specified, leave this parameter blank.
  job_config.engine.image_url
    string    Custom image URL selected by an algorithm.
  job_config.code_tree.name
    string    **Definition**: Name of the current directory in the algorithm directory tree.
    **Range**: N/A
  job_config.parameters_customization
    boolean    Whether the algorithm allows hyperparameter customization during training job creation.
  resource_requirements.[N].key
    string    Resource constraint. The options are as follows:
    - **flavor_type**: flavor type, which can be **CPU**[, **Ascend**,](tag:hc,hk,fcs_super) or **GPU**.
    - **device_distributed_mode**: whether to support multi-card training. The value can be **multiple** (supported) or **singular** (not supported).
    - **host_distributed_mode**: whether to support distributed training. The value can be **multiple** (supported) or **singular** (not supported).
  resource_requirements.[N].value.[N]
    array<string>    Value of the resource constraint key.
  resource_requirements.[N].operator
    string    Relationship between keys and values. Currently, only **in** is supported. For example, **flavor_type in [CPU,GPU]**.
  advanced_config.auto_search.skip_search_params
    string    Hyperparameter parameters that need to be skipped.
  advanced_config.auto_search.reward_attrs.[N].name
    string    Metric name.
  advanced_config.auto_search.reward_attrs.[N].mode
    string    Search mode.
    - **max**: A larger metric value is preferred.
    - **min**: A smaller metric value is preferred.
  advanced_config.auto_search.reward_attrs.[N].regex
    string    Regular expression of a metric.
  advanced_config.auto_search.search_params.[N].name
    string    Hyperparameter name.
  advanced_config.auto_search.search_params.[N].param_type
    string    Parameter type.
    - **continuous**: The hyperparameter is of the continuous type. When an algorithm is used in a training job, continuous hyperparameters are displayed as text boxes on the console.
    - **discrete**: The hyperparameter is of the discrete type. When an algorithm is used in a training job, discrete hyperparameters are displayed as drop-down lists on the console.
  advanced_config.auto_search.search_params.[N].lower_bound
    string    Lower bound of the hyperparameter.
  advanced_config.auto_search.search_params.[N].upper_bound
    string    Upper bound of the hyperparameter.
  advanced_config.auto_search.search_params.[N].discrete_points_num
    string    Number of discrete points of a continuous hyperparameter.
  advanced_config.auto_search.search_params.[N].discrete_values
    string    List of discrete hyperparameter values.
  advanced_config.auto_search.algo_configs.[N].name
    string    Name of the search algorithm.
  advanced_config.auto_search.algo_configs.[N].params.[N].key
    string    Parameter key.
  advanced_config.auto_search.algo_configs.[N].params.[N].value
    string    Parameter value.
  advanced_config.auto_search.algo_configs.[N].params.[N].type
    string    Parameter type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "advanced_config": {},
  "job_config": {
    "boot_file": "/algo-test/pytorch/work1/code/test-pytorch.py",
    "code_dir": "/algo-test/pytorch/work1/code/",
    "code_tree": {
      "children": [
        {
          "name": "test-pytorch.py"
        }
      ],
      "name": "code/"
    },
    "command": "",
    "engine": {
      "engine_id": "pytorch-cp36-1.3.0",
      "engine_name": "PyTorch",
      "engine_version": "PyTorch-1.3.0-python3.6"
    },
    "inputs": [
      {
        "description": "name to translate",
        "name": "data_url"
      }
    ],
    "outputs": [
      {
        "description": "name to translate",
        "name": "train_url"
      }
    ],
    "parameters": [
      {
        "constraint": {
          "editable": true,
          "required": false,
          "sensitive": false,
          "type": "String",
          "valid_range": [],
          "valid_type": "None"
        },
        "description": "",
        "i18n_description": null,
        "name": "test-parameter",
        "value": "10"
      }
    ],
    "parameters_customization": true
  },
  "metadata": {
    "ai_project": "default-ai-project",
    "api_version": "",
    "attr_list": null,
    "create_time": 1636600721742,
    "description": "This is a ModelArts algorithm",
    "domain_id": "xxxxxxxxxxxxxxxxxxxxxxxxxx",
    "id": "2e5451fe-913f-4492-821a-2981031382f7",
    "is_valid": true,
    "name": "TestModelArtsalgorithm",
    "size": 4791,
    "source": "custom",
    "state": "",
    "tags": null,
    "update_time": 0,
    "user_name": "",
    "version_num": 0,
    "workspace_id": "0"
  },
  "resource_requirements": null
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
