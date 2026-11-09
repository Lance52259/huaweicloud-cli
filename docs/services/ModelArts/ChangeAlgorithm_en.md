# ChangeAlgorithm

This API is used to modify an algorithm.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/algorithms/{{algorithm_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --algorithm_id
    required    string    path    Algorithm ID.
  --advanced_config.auto_search.algo_configs.[N].name
    optional    string    body    Name of the search algorithm.
  --advanced_config.auto_search.algo_configs.[N].params.[N].key
    optional    string    body    Parameter key.
  --advanced_config.auto_search.algo_configs.[N].params.[N].type
    optional    string    body    Parameter type.
  --advanced_config.auto_search.algo_configs.[N].params.[N].value
    optional    string    body    Parameter value.
  --advanced_config.auto_search.reward_attrs.[N].mode
    optional    string    body    Search mode. - If **max** is specified, the larger the metric value, the better. - If **min** is specified, the smaller the metric value, the better.
  --advanced_config.auto_search.reward_attrs.[N].name
    optional    string    body    Metric name.
  --advanced_config.auto_search.reward_attrs.[N].regex
    optional    string    body    Regular expression of a metric.
  --advanced_config.auto_search.search_params.[N].discrete_points_num
    optional    string    body    Number of discrete points of a hyperparameter with continuous values.
  --advanced_config.auto_search.search_params.[N].discrete_values.[N]
    optional    array<string>    body    Discrete hyperparameter values.
  --advanced_config.auto_search.search_params.[N].lower_bound
    optional    string    body    Lower bound of the hyperparameter.
  --advanced_config.auto_search.search_params.[N].name
    optional    string    body    Hyperparameter name.
  --advanced_config.auto_search.search_params.[N].param_type
    optional    string    body    Parameter type.  - **continuous**: The hyperparameter is of the continuous type. When an algorithm is used in a training job, continuous hyperparameters are displayed as text boxes on the console.  - **discrete**: The hyperparameter is of the discrete type. When an algorithm is used in a training job, discrete hyperparameters are displayed as drop-down lists on the console.
  --advanced_config.auto_search.search_params.[N].upper_bound
    optional    string    body    Upper bound of the hyperparameter.
  --advanced_config.auto_search.skip_search_params
    optional    string    body    Hyperparameter parameters that need to be skipped.
  --job_config.boot_file
    optional    string    body    Code boot file of the algorithm, which must be stored in the code directory, for example, **/usr/app/boot.py**. This parameter must be used with **code_dir**.
  --job_config.code_dir
    optional    string    body    Algorithm code directory, for example, **/usr/app/**. This parameter must be used together with **boot_file**.
  --job_config.command
    optional    string    body    Container boot command of a custom image algorithm.
  --job_config.engine.engine_id
    optional    string    body    Engine ID selected for an algorithm.
  --job_config.engine.engine_name
    optional    string    body    Engine version name selected for an algorithm. If **engine_id** is specified, leave this parameter blank.
  --job_config.engine.engine_version
    optional    string    body    Engine version name selected for an algorithm. If **engine_id** is specified, leave this parameter blank.
  --job_config.engine.image_url
    optional    string    body    Custom image URL selected for an algorithm.
  --job_config.inputs.[N].description
    optional    string    body    Description of the data input channel.
  --job_config.inputs.[N].name
    optional    string    body    Name of the data input channel.
  --job_config.inputs.[N].remote_constraints.[N].attributes.[N].{*}
    optional    string    body    -
  --job_config.inputs.[N].remote_constraints.[N].data_type
    optional    string    body    Data input type. The data storage location (OBS) and ModelArts dataset are supported.
  --job_config.outputs.[N].description
    optional    string    body    Description of the data output channel.
  --job_config.outputs.[N].name
    optional    string    body    Name of the data output channel.
  --job_config.parameters.[N].constraint.editable
    optional    boolean    body    Whether the parameter is editable.
  --job_config.parameters.[N].constraint.required
    optional    boolean    body    Whether the parameter is mandatory.
  --job_config.parameters.[N].constraint.sensitive
    optional    boolean    body    Whether the parameter is sensitive. This function is not implemented currently.
  --job_config.parameters.[N].constraint.type
    optional    string    body    Parameter type.
  --job_config.parameters.[N].constraint.valid_range.[N]
    optional    array<string>    body    Valid range.
  --job_config.parameters.[N].constraint.valid_type
    optional    string    body    Valid type.
  --job_config.parameters.[N].description
    optional    string    body    Parameter description.
  --job_config.parameters.[N].i18n_description.description
    optional    string    body    Description.
  --job_config.parameters.[N].i18n_description.language
    optional    string    body    Internationalization language.
  --job_config.parameters.[N].name
    optional    string    body    Parameter name.
  --job_config.parameters.[N].value
    optional    string    body    Parameter value.
  --job_config.parameters_customization
    optional    boolean    body    Whether the algorithm allows hyperparameter customization during training job creation.
  --metadata.ai_project
    optional    string    body    AI project to which a specified algorithm belongs. The default value is **default-ai-project**. The AI project has been brought offline. Ignore it.
  --metadata.description
    optional    string    body    Algorithm description, which consists of 0 to 256 characters. The default value is **NULL**.
  --metadata.id
    optional    integer    body    Algorithm UUID. You do not need to set this parameter when creating an algorithm.
  --metadata.name
    optional    string    body    Algorithm name. The value must contain 1 to 64 characters consisting of only digits, letters, underscores (_), and hyphens (-).
  --metadata.workspace_id
    optional    string    body    Workspace where a specified algorithm is located. The default value is **0**, indicating the default workspace.
  --resource_requirements.[N].key
    optional    string    body    Resource constraint. The options are as follows:
    - **flavor_type**: flavor type, which can be **CPU**[, **Ascend**,](tag:hc,hk,fcs_super) or **GPU**.
    - **device_distributed_mode**: whether to support multi-card training. The value can be **multiple** (supported) or **singular** (not supported).
    - **host_distributed_mode**: whether to support distributed training. The value can be **multiple** (supported) or **singular** (not supported).
  --resource_requirements.[N].operator
    optional    string    body    Relationship between keys and values. Currently, only **in** is supported. For example, **flavor_type in [CPU,GPU]**.
  --resource_requirements.[N].values.[N]
    optional    array<string>    body    Value of the resource constraint key.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ChangeAlgorithm --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ChangeAlgorithm --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "advanced_config": {
      "auto_search": {
        "algo_configs": [
          {
            "name": "string",
            "params": [
              {
                "key": "string",
                "type": "string",
                "value": "string"
              }
            ]
          }
        ],
        "reward_attrs": [
          {
            "mode": "string",
            "name": "string",
            "regex": "string"
          }
        ],
        "search_params": [
          {
            "discrete_points_num": "string",
            "discrete_values": [
              {}
            ],
            "lower_bound": "string",
            "name": "string",
            "param_type": "string",
            "upper_bound": "string"
          }
        ],
        "skip_search_params": "string"
      }
    },
    "job_config": {
      "boot_file": "string",
      "code_dir": "string",
      "command": "string",
      "engine": {
        "engine_id": "string",
        "engine_name": "string",
        "engine_version": "string",
        "image_url": "string"
      },
      "inputs": [
        {
          "description": "string",
          "name": "string",
          "remote_constraints": [
            {
              "attributes": [
                {
                  "{*}": "value"
                }
              ],
              "data_type": "string"
            }
          ]
        }
      ],
      "outputs": [
        {
          "description": "string",
          "name": "string"
        }
      ],
      "parameters": [
        {
          "constraint": {
            "editable": true,
            "required": true,
            "sensitive": true,
            "type": "string",
            "valid_range": [
              {}
            ],
            "valid_type": "string"
          },
          "description": "string",
          "i18n_description": {
            "description": "string",
            "language": "string"
          },
          "name": "string",
          "value": "string"
        }
      ],
      "parameters_customization": true
    },
    "metadata": {
      "ai_project": "string",
      "description": "string",
      "id": 0,
      "name": "string",
      "workspace_id": "string"
    },
    "resource_requirements": [
      {
        "key": "string",
        "operator": "string",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "algorithm_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ChangeAlgorithm --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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

### Successful response example (HTTP 201)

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
    "description": "This is a ModelArts algorithm modified",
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
