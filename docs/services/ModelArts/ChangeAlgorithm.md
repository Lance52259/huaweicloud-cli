# ChangeAlgorithm

更新算法。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/algorithms/{{algorithm_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --algorithm_id
    required    string    path    算法ID。
  --advanced_config.auto_search.algo_configs.[N].name
    optional    string    body    搜索算法名称。
  --advanced_config.auto_search.algo_configs.[N].params.[N].key
    optional    string    body    参数键。
  --advanced_config.auto_search.algo_configs.[N].params.[N].type
    optional    string    body    参数种类。
  --advanced_config.auto_search.algo_configs.[N].params.[N].value
    optional    string    body    参数值。
  --advanced_config.auto_search.reward_attrs.[N].mode
    optional    string    body    搜索方向。 - max指定时表示指标值越大越好； - min指定时表示指标值越小越好。
  --advanced_config.auto_search.reward_attrs.[N].name
    optional    string    body    指标名称。
  --advanced_config.auto_search.reward_attrs.[N].regex
    optional    string    body    指标正则表达式。
  --advanced_config.auto_search.search_params.[N].discrete_points_num
    optional    string    body    连续型超参离散化取值个数。
  --advanced_config.auto_search.search_params.[N].discrete_values.[N]
    optional    array<string>    body    离散型超参的取值列表。
  --advanced_config.auto_search.search_params.[N].lower_bound
    optional    string    body    超参下界。
  --advanced_config.auto_search.search_params.[N].name
    optional    string    body    超参名称。
  --advanced_config.auto_search.search_params.[N].param_type
    optional    string    body    参数类型。 - continuous：指定时表示这个超参是连续类型的。连续类型的超参在算法使用于训练作业时，控制台显示为输入框。 - discrete：指定时表示这个超参是离散类型的。离散类型的超参在算法使用于训练作业时，控制台显示为下拉选择框架。
  --advanced_config.auto_search.search_params.[N].upper_bound
    optional    string    body    超参上界。
  --advanced_config.auto_search.skip_search_params
    optional    string    body    需要排除的超参组合。
  --job_config.boot_file
    optional    string    body    算法的代码启动文件，需要在代码目录下。如：“/usr/app/boot.py”。应与code_dir一同出现。
  --job_config.code_dir
    optional    string    body    算法的代码目录。如：“/usr/app/”。应与boot_file一同出现。
  --job_config.command
    optional    string    body    自定义镜像算法的容器启动命令。
  --job_config.engine.engine_id
    optional    string    body    算法选择的引擎规格ID。
  --job_config.engine.engine_name
    optional    string    body    算法选择的引擎版本名称。若填入engine_id则无需填写。
  --job_config.engine.engine_version
    optional    string    body    算法选择的引擎版本名称。若填入engine_id则无需填写。
  --job_config.engine.image_url
    optional    string    body    算法选择的自定义镜像地址。
  --job_config.inputs.[N].description
    optional    string    body    数据输入通道描述信息。
  --job_config.inputs.[N].name
    optional    string    body    数据输入通道名称。
  --job_config.inputs.[N].remote_constraints.[N].attributes.[N].{*}
    optional    string    body    -
  --job_config.inputs.[N].remote_constraints.[N].data_type
    optional    string    body    数据输入类型，支持数据存储位置（OBS）、ModelArts数据集两种方式。
  --job_config.outputs.[N].description
    optional    string    body    数据输出通道描述信息。
  --job_config.outputs.[N].name
    optional    string    body    数据输出通道名称。
  --job_config.parameters.[N].constraint.editable
    optional    boolean    body    是否可编辑。
  --job_config.parameters.[N].constraint.required
    optional    boolean    body    是否必须。
  --job_config.parameters.[N].constraint.sensitive
    optional    boolean    body    是否敏感。该功能暂未实现。
  --job_config.parameters.[N].constraint.type
    optional    string    body    参数种类。
  --job_config.parameters.[N].constraint.valid_range.[N]
    optional    array<string>    body    有效范围。
  --job_config.parameters.[N].constraint.valid_type
    optional    string    body    有效种类。
  --job_config.parameters.[N].description
    optional    string    body    参数描述信息。
  --job_config.parameters.[N].i18n_description.description
    optional    string    body    描述信息。
  --job_config.parameters.[N].i18n_description.language
    optional    string    body    国际语种。
  --job_config.parameters.[N].name
    optional    string    body    参数名称。
  --job_config.parameters.[N].value
    optional    string    body    参数值。
  --job_config.parameters_customization
    optional    boolean    body    算法是否允许创建训练作业时自定义超参。
  --metadata.ai_project
    optional    string    body    指定算法所属的ai项目，默认值为"default-ai-project"。ai项目已下线，无需关注。
  --metadata.description
    optional    string    body    对算法的描述，默认为“NULL”，字符串的长度限制为[0, 256]。
  --metadata.id
    optional    integer    body    算法uuid，创建算法时无需填写。
  --metadata.name
    optional    string    body    算法名称。限制为1-64位只含数字、字母、下划线和中划线的名称。
  --metadata.workspace_id
    optional    string    body    指定算法所处的工作空间，默认值为“0”。“0” 为默认的工作空间。
  --resource_requirements.[N].key
    optional    string    body    资源约束，可选键值如：
    - flavor_type（资源类型），对应值可选择CPU、GPU[或Ascend](tag:hc,hk,fcs_super)；
    - device_distributed_mode（是否支持多卡训练），对应值可选择multiple（支持）、singular（不支持）；
    - host_distributed_mode（是否支持分布式训练），对应值可选择multiple（支持）、singular（不支持）。
  --resource_requirements.[N].operator
    optional    string    body    键与值关系，当前只支持in。例如flavor_type in [CPU,GPU]。
  --resource_requirements.[N].values.[N]
    optional    array<string>    body    资源约束键对应值。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts ChangeAlgorithm --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ChangeAlgorithm --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts ChangeAlgorithm --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  metadata.id
    string    **参数解释**：算法id，创建算法时无需填写。
    **取值范围**：不涉及。
  metadata.name
    string    算法名称。限制为1-64位只含数字、字母、下划线和中划线的名称。
  metadata.description
    string    对算法的描述，默认为“NULL”，字符串的长度限制为[0, 256]。
  metadata.workspace_id
    string    指定算法所处的工作空间，默认值为“0”。“0” 为默认的工作空间。
  metadata.ai_project
    string    指定算法所属的ai项目，默认值为"default-ai-project"。ai项目已下线，无需关注。
  metadata.user_name
    string    用户名称。
  metadata.domain_id
    string    用户的domainID。
  metadata.source
    string    算法来源类型。
  metadata.api_version
    string    算法api版本，标识新旧版。
  metadata.is_valid
    boolean    **参数解释**：算法可用性。
    **取值范围**：
    - true：可用
    - false：不可用
  metadata.state
    string    算法状态。
  metadata.tags.[N].{*}
    string    -
  metadata.attr_list.[N]
    array<string>    算法属性列表。
  metadata.version_num
    integer    算法版本数量，默认为0。
  metadata.size
    integer    算法大小。
  metadata.create_time
    integer    算法创建时间戳。
  metadata.update_time
    integer    算法更新时间戳。
  job_config.code_dir
    string    算法的代码目录。如：“/usr/app/”。应与boot_file一同出现。
  job_config.boot_file
    string    算法的代码启动文件，需要在代码目录下。如：“/usr/app/boot.py”。应与code_dir一同出现。
  job_config.command
    string    自定义镜像算法的容器启动命令。
  job_config.parameters.[N].name
    string    参数名称。
  job_config.parameters.[N].value
    string    参数值。
  job_config.parameters.[N].description
    string    参数描述信息。
  job_config.parameters.[N].constraint.type
    string    参数种类。
  job_config.parameters.[N].constraint.editable
    boolean    是否可编辑。
  job_config.parameters.[N].constraint.required
    boolean    是否必须。
  job_config.parameters.[N].constraint.sensitive
    boolean    是否敏感。该功能暂未实现。
  job_config.parameters.[N].constraint.valid_type
    string    有效种类。
  job_config.parameters.[N].constraint.valid_range.[N]
    array<string>    有效范围。
  job_config.parameters.[N].i18n_description.language
    string    国际语种[，可选值如下：
    - zh-cn（中文）
    - en-us（英文）](tag:hc,hk)
  job_config.parameters.[N].i18n_description.description
    string    国际化语种的描述信息。
  job_config.inputs.[N].name
    string    数据输入通道名称。
  job_config.inputs.[N].description
    string    数据输入通道描述信息。
  job_config.inputs.[N].remote_constraints.[N].data_type
    string    数据输入类型，包括数据存储位置、数据集两种方式。
  job_config.inputs.[N].remote_constraints.[N].attributes.[N].{*}
    string    -
  job_config.outputs.[N].name
    string    数据输出通道名称。
  job_config.outputs.[N].description
    string    数据输出通道描述信息。
  job_config.engine.engine_id
    string    算法选择的引擎规格ID。
  job_config.engine.engine_name
    string    算法选择的引擎版本名称。若填入engine_id则无需填写。
  job_config.engine.engine_version
    string    算法选择的引擎版本名称。若填入engine_id则无需填写。
  job_config.engine.image_url
    string    算法选择的自定义镜像地址。
  job_config.code_tree.name
    string    **参数解释**：算法目录树当前层级目录名。
    **取值范围**：不涉及。
  job_config.parameters_customization
    boolean    算法是否允许创建训练作业时自定义超参。
  resource_requirements.[N].key
    string    资源约束，可选值如下：
    - 资源类型（flavor_type），对应值可选择CPU、GPU[或Ascend](tag:hc,hk,fcs_super)；
    - 是否支持多卡训练（device_distributed_mode），对应值可选择支持（multiple）、不支持（singular）；
    - 是否支持分布式训练（host_distributed_mode），对应值可选择支持（multiple）、不支持（singular）。
  resource_requirements.[N].value.[N]
    array<string>    资源约束键对应值。
  resource_requirements.[N].operator
    string    键与值关系，当前只支持in。例如flavor_type in [CPU,GPU]。
  advanced_config.auto_search.skip_search_params
    string    需要排除的超参组合。
  advanced_config.auto_search.reward_attrs.[N].name
    string    指标名称。
  advanced_config.auto_search.reward_attrs.[N].mode
    string    搜索方向。
    - max指定时表示指标值越大越好；
    - min指定时表示指标值越小越好。
  advanced_config.auto_search.reward_attrs.[N].regex
    string    指标正则表达式。
  advanced_config.auto_search.search_params.[N].name
    string    超参名称。
  advanced_config.auto_search.search_params.[N].param_type
    string    参数类型。
    - continuous：指定时表示这个超参是连续类型的。连续类型的超参在算法使用于训练作业时，控制台显示为输入框。
    - discrete：指定时表示这个超参是离散类型的。离散类型的超参在算法使用于训练作业时，控制台显示为下拉选择框架。
  advanced_config.auto_search.search_params.[N].lower_bound
    string    超参下界。
  advanced_config.auto_search.search_params.[N].upper_bound
    string    超参上界。
  advanced_config.auto_search.search_params.[N].discrete_points_num
    string    连续型超参离散化取值个数。
  advanced_config.auto_search.search_params.[N].discrete_values
    string    离散型超参的取值列表。
  advanced_config.auto_search.algo_configs.[N].name
    string    搜索算法名称。
  advanced_config.auto_search.algo_configs.[N].params.[N].key
    string    参数键。
  advanced_config.auto_search.algo_configs.[N].params.[N].value
    string    参数值。
  advanced_config.auto_search.algo_configs.[N].params.[N].type
    string    参数种类。
```

## 输出示例

### 成功响应示例（HTTP 201）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
