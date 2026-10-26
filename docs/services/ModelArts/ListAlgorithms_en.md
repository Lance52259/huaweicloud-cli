# ListAlgorithms

This API is used to query the algorithm list.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/algorithms`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_by
    optional    string    query    Condition for grouping the algorithms to be queried.
  --limit
    optional    integer    query    Limit of algorithms to be queried. The value ranges from 1 to 50.
  --offset
    optional    integer    query    Offset for querying algorithms. The minimum value is **0**. For example, if this parameter is set to **1**, the query starts from the second one.
  --order
    optional    string    query    Order of queried algorithms. The default value is **desc**, indicating that queried algorithms are sorted in descending order. You can also select asc to sort the records in ascending order.
  --searches
    optional    string    query    Filter criteria for algorithms to be queried, for example, fuzzy match by the algorithm name.
  --sort_by
    optional    string    query    Metric for sorting algorithms to be queried. **create_time** is used by default.
  --workspace_id
    optional    string    query    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListAlgorithms --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListAlgorithms --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "group_by": "value",
    "limit": 1,
    "offset": 1,
    "order": "value",
    "searches": "value",
    "sort_by": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListAlgorithms --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of queried algorithms of the current user.
  count
    integer    Total number of algorithms that meet the search criteria of the current user.
  limit
    integer    Maximum number of queried algorithms of the current user.
  offset
    integer    Offset of all algorithm queries of the current user.
  sort_by
    string    Fields used to sort queried algorithms of the current user.
  order
    string    Order of queried algorithms of the current user. The default value is **desc**, indicating the descending order. You can also set this parameter to **asc**, indicating the ascending order.
  group_by
    string    Grouping mode of queried algorithms of the current user.
  items.[N].metadata.id
    string    **Definition**: Algorithm ID. You do not need to set this parameter when creating an algorithm.
    **Range**: N/A
  items.[N].metadata.name
    string    Algorithm name. The value must contain 1 to 64 characters consisting of only digits, letters, underscores (_), and hyphens (-).
  items.[N].metadata.description
    string    Description of the algorithm. The value is a string of [0, 256] characters. The default value is NULL.
  items.[N].metadata.workspace_id
    string    Workspace where a specified algorithm is located. The default value is **0**. The value 0 indicates the default workspace.
  items.[N].metadata.ai_project
    string    AI project to which a specified algorithm belongs. The default value is **default-ai-project**. The AI project has been brought offline. Ignore it.
  items.[N].metadata.user_name
    string    Username.
  items.[N].metadata.domain_id
    string    Domain ID of a user.
  items.[N].metadata.source
    string    Algorithm source.
  items.[N].metadata.api_version
    string    Algorithm API version, which identifies the old and new ones.
  items.[N].metadata.is_valid
    boolean    **Definition**: Algorithm availability.
    **Range**
    - **true**: available
    - **false**: unavailable
  items.[N].metadata.state
    string    Algorithm state.
  items.[N].metadata.tags.[N].{*}
    string    -
  items.[N].metadata.attr_list.[N]
    array<string>    Algorithm attribute list.
  items.[N].metadata.version_num
    integer    Number of algorithm versions. The default value is **0**.
  items.[N].metadata.size
    integer    Algorithm size.
  items.[N].metadata.create_time
    integer    Timestamp when the algorithm is created.
  items.[N].metadata.update_time
    integer    Timestamp when the algorithm is updated.
  items.[N].job_config.code_dir
    string    Algorithm code directory, for example, **/usr/app/**. This parameter must be used together with **boot_file**.
  items.[N].job_config.boot_file
    string    Code boot file of the algorithm, which must be stored in the code directory, for example, **/usr/app/boot.py**. This parameter must be used with **code_dir**.
  items.[N].job_config.command
    string    Container startup command of a custom image algorithm.
  items.[N].job_config.parameters.[N].name
    string    Parameter name.
  items.[N].job_config.parameters.[N].value
    string    Parameter value.
  items.[N].job_config.parameters.[N].description
    string    Parameter description.
  items.[N].job_config.parameters.[N].constraint.type
    string    Parameter type.
  items.[N].job_config.parameters.[N].constraint.editable
    boolean    Whether the parameter is editable.
  items.[N].job_config.parameters.[N].constraint.required
    boolean    Whether the parameter is mandatory.
  items.[N].job_config.parameters.[N].constraint.sensitive
    boolean    Whether the parameter is sensitive This function is not implemented currently.
  items.[N].job_config.parameters.[N].constraint.valid_type
    string    Valid type.
  items.[N].job_config.parameters.[N].constraint.valid_range.[N]
    array<string>    Valid range.
  items.[N].job_config.parameters.[N].i18n_description.language
    string    International language[. The options are as follows:
    - zh-cn (Chinese)
    - En-us] (tag:hc,hk)
  items.[N].job_config.parameters.[N].i18n_description.description
    string    Description of an international language.
  items.[N].job_config.inputs.[N].name
    string    Name of the data input channel.
  items.[N].job_config.inputs.[N].description
    string    Description of the data input channel.
  items.[N].job_config.inputs.[N].remote_constraints.[N].data_type
    string    Data input type, including the data storage location and dataset.
  items.[N].job_config.inputs.[N].remote_constraints.[N].attributes.[N].{*}
    string    -
  items.[N].job_config.outputs.[N].name
    string    Name of the data output channel.
  items.[N].job_config.outputs.[N].description
    string    Description of the data output channel.
  items.[N].job_config.engine.engine_id
    string    Engine ID selected for an algorithm.
  items.[N].job_config.engine.engine_name
    string    Engine version name selected for an algorithm. If **engine_id** is specified, leave this parameter blank.
  items.[N].job_config.engine.engine_version
    string    Engine version name selected for an algorithm. If **engine_id** is specified, leave this parameter blank.
  items.[N].job_config.engine.image_url
    string    Custom image URL selected by an algorithm.
  items.[N].job_config.code_tree.name
    string    **Definition**: Name of the current directory in the algorithm directory tree.
    **Range**: N/A
  items.[N].job_config.parameters_customization
    boolean    Whether the algorithm allows hyperparameter customization during training job creation.
  items.[N].resource_requirements.[N].key
    string    Resource constraint. The options are as follows:
    - **flavor_type**: flavor type, which can be **CPU**[, **Ascend**,](tag:hc,hk,fcs_super) or **GPU**.
    - **device_distributed_mode**: whether to support multi-card training. The value can be **multiple** (supported) or **singular** (not supported).
    - **host_distributed_mode**: whether to support distributed training. The value can be **multiple** (supported) or **singular** (not supported).
  items.[N].resource_requirements.[N].value.[N]
    array<string>    Value of the resource constraint key.
  items.[N].resource_requirements.[N].operator
    string    Relationship between keys and values. Currently, only **in** is supported. For example, **flavor_type in [CPU,GPU]**.
  items.[N].advanced_config.auto_search.skip_search_params
    string    Hyperparameter parameters that need to be skipped.
  items.[N].advanced_config.auto_search.reward_attrs.[N].name
    string    Metric name.
  items.[N].advanced_config.auto_search.reward_attrs.[N].mode
    string    Search mode.
    - **max**: A larger metric value is preferred.
    - **min**: A smaller metric value is preferred.
  items.[N].advanced_config.auto_search.reward_attrs.[N].regex
    string    Regular expression of a metric.
  items.[N].advanced_config.auto_search.search_params.[N].name
    string    Hyperparameter name.
  items.[N].advanced_config.auto_search.search_params.[N].param_type
    string    Parameter type.
    - **continuous**: The hyperparameter is of the continuous type. When an algorithm is used in a training job, continuous hyperparameters are displayed as text boxes on the console.
    - **discrete**: The hyperparameter is of the discrete type. When an algorithm is used in a training job, discrete hyperparameters are displayed as drop-down lists on the console.
  items.[N].advanced_config.auto_search.search_params.[N].lower_bound
    string    Lower bound of the hyperparameter.
  items.[N].advanced_config.auto_search.search_params.[N].upper_bound
    string    Upper bound of the hyperparameter.
  items.[N].advanced_config.auto_search.search_params.[N].discrete_points_num
    string    Number of discrete points of a continuous hyperparameter.
  items.[N].advanced_config.auto_search.search_params.[N].discrete_values
    string    List of discrete hyperparameter values.
  items.[N].advanced_config.auto_search.algo_configs.[N].name
    string    Name of the search algorithm.
  items.[N].advanced_config.auto_search.algo_configs.[N].params.[N].key
    string    Parameter key.
  items.[N].advanced_config.auto_search.algo_configs.[N].params.[N].value
    string    Parameter value.
  items.[N].advanced_config.auto_search.algo_configs.[N].params.[N].type
    string    Parameter type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "group_by": "",
  "items": [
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
  ],
  "limit": 1,
  "offset": 0,
  "order": "desc",
  "sort_by": "create_time",
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
