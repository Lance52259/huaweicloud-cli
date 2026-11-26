# UpdateAsset

更新资产接口用于在ModelArts平台上修改指定资产的属性信息，包括资产名称、描述、系列、能力、启用状态、标签及自定义属性等。
该接口适用于以下场景：当用户需要修改已有资产的元数据信息或调整资产状态时，可以通过此接口进行更新。使用该接口的前提条件是用户已具备项目访问权限，并已知目标资产的ID。平台将在校验资产存在性及归属权限后将更新应用到目标资产及其同组资产上。若资产不存在、为预置资产不可修改或用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/assets/{{asset_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --asset_id
    required    string    path    **参数解释**：资产id。
    **约束限制**：1-36字符，英文字母，数字，下划线，中划线。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --workspace_id
    optional    string    query    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
  --asset_capabilities.[N]
    optional    array<string>    body    **参数解释**：资产能力，为自由文本字符串列表(非严格枚举)。推荐使用以下约定值：例如TextGeneration,ImageUnderstanding,ImageGeneration,VideoGeneration,AgenticRL,Other。
    **约束限制**：每个元素1-40位字符，仅支持英文字母、数字、下划线和中划线；最多10个元素。
  --asset_desc
    optional    string    body    **参数解释**：资产描述。
    **约束限制**：0-512位字符，不能包含英文尖括号（即 < 或 >）。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --asset_group_desc
    optional    string    body    **参数解释**：资产组描述。
    **约束限制**：0-512位字符，不能包含英文尖括号（即 < 或 >）。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --asset_name
    optional    string    body    **参数解释**：资产名称。
    **约束限制**：1-128位字符，只包含中文、字母、数字、中划线、下划线。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --asset_series
    optional    string    body    **参数解释**：资产品牌，例如DeepSeek,Qwen,Wan,GPT,Llama,GLM,ERNIE,Mistral,Kimi,Other。
    **约束限制**：1-40位字符，仅支持英文字母、数字、下划线和中划线。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --enabled
    optional    boolean    body    **参数解释**：资产是否可用。
    **约束限制**：不涉及。
    **取值范围**：
    - true：可用
    - false：不可用
    **默认取值**：不涉及。
  --is_deleted
    optional    boolean    body    **参数解释**：数据集资产是否被软删除。
    **约束限制**：不涉及。
    **取值范围**：
    - true：已删除
    - false：未删除
    **默认取值**：不涉及。
  --properties.arguments.[N].arg_display_type
    optional    string    body    **参数解释**：参数前端组件类型
  --properties.arguments.[N].asset_codes
    optional    string    body    **参数解释**：资产代码,type为large_model时可用,多个以','分隔
  --properties.arguments.[N].asset_types
    optional    string    body    **参数解释**：资产类型,type为large_model时可用,多个以','分隔
  --properties.arguments.[N].between
    optional    boolean    body    **参数解释**：是否为区间型数值
  --properties.arguments.[N].dataset_catalog.[N]
    optional    array<string>    body    **参数解释**：数据集来源，type为dataset时可用
  --properties.arguments.[N].default_value
    optional    string    body    **参数解释**：参数默认值，用户不可见且必填的参数必须提供默认值
  --properties.arguments.[N].depend_args.[N].key
    optional    string    body    **参数解释**：依赖的参数key值
  --properties.arguments.[N].depend_args.[N].value
    optional    string    body    **参数解释**：依赖的参数value值,多个值用','分隔
  --properties.arguments.[N].items.[N].name
    optional    string    body    **参数解释**：参数名。
  --properties.arguments.[N].items.[N].tips
    optional    string    body    **参数解释**：参数说明
  --properties.arguments.[N].items.[N].value
    optional    string    body    **参数解释**：参数值
  --properties.arguments.[N].key
    optional    string    body    **参数解释**：参数键
  --properties.arguments.[N].max
    optional    number    body    **参数解释**：参数最大值，数值型参数必填
  --properties.arguments.[N].min
    optional    number    body    **参数解释**：参数最小值，数值型参数必填
  --properties.arguments.[N].name
    optional    string    body    **参数解释**：参数名称
  --properties.arguments.[N].required
    optional    boolean    body    **参数解释**：参数是否必填，默认false
  --properties.arguments.[N].sub_asset_type
    optional    string    body    **参数解释**：模型的子资产类型,type为large_model时可用
  --properties.arguments.[N].task_category.[N]
    optional    array<string>    body    **参数解释**：数据集支持的任务类型，type为dataset时可用
  --properties.arguments.[N].tips
    optional    string    body    **参数解释**：参数说明
  --properties.arguments.[N].type
    optional    string    body    算子参数的类型枚举，表示参数值的数据类型，枚举值：
    - INT
    - FLOAT
    - STRING
    - ENUM
    - LIST
    - BOOLEAN
    - LARGE_MODEL
    - OBS
    - LABEL_FILTER
    - DATASET
    - DYNAMIC_INPUT_LIST
    - PROMPT
    - OUTPUT_TASK_CATEGORY
  --properties.arguments.[N].visible
    optional    boolean    body    **参数解释**：该参数界面是否展示给用户配置，默认true
  --properties.data_copyright
    optional    string    body    **参数解释**：数据集资产版权信息，包含数据集信息，License和地址。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --properties.dataset_num
    optional    integer    body    **参数解释**：数据集的条数。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --properties.dataset_size
    optional    integer    body    **参数解释**：数据集资产资源文件总大小。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --properties.manifest_file_path
    optional    string    body    **参数解释**：数据集资产索引文件地址。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --properties.prompt_config
    optional    string    body    **参数解释**：数据集资产评测模版相对地址。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --properties.updater
    optional    string    body    **参数解释**：数据集资产修改人信息。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --status
    optional    string    body    **参数解释**：数据集资产的上下线状态。
    **约束限制**：不涉及。
    **取值范围**：枚举值：
    - online：上线
    - offline：下线
    - waiting: 等待中
    **默认取值**：不涉及。
  --tags.{*}.[N]
    optional    array<string>    body    **参数解释**：资产tag。
    **约束限制**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts UpdateAsset --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts UpdateAsset --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "asset_capabilities": [
      {}
    ],
    "asset_desc": "string",
    "asset_group_desc": "string",
    "asset_name": "string",
    "asset_series": "DeepSeek,Qwen,Wan,GPT,Llama,GLM,ERNIE,Mistral,Kimi,Other",
    "enabled": true,
    "is_deleted": true,
    "properties": {
      "arguments": [
        {
          "arg_display_type": "string",
          "asset_codes": "string",
          "asset_types": "string",
          "between": true,
          "dataset_catalog": [
            {}
          ],
          "default_value": "string",
          "depend_args": [
            {
              "key": "string",
              "value": "string"
            }
          ],
          "items": [
            {
              "name": "string",
              "tips": "string",
              "value": "string"
            }
          ],
          "key": "string",
          "max": 0,
          "min": 0,
          "name": "string",
          "required": true,
          "sub_asset_type": "string",
          "task_category": [
            {}
          ],
          "tips": "string",
          "type": "INT",
          "visible": true
        }
      ],
      "data_copyright": "string",
      "dataset_num": 0,
      "dataset_size": 0,
      "manifest_file_path": "string",
      "prompt_config": "string",
      "updater": "string"
    },
    "status": "online",
    "tags": {
      "{*}": [
        {}
      ]
    }
  },
  "path": {
    "asset_id": "value",
    "project_id": "value"
  },
  "query": {
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts UpdateAsset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  asset_id
    string    **参数解释**：资产id。
    **取值范围**：不涉及。
  parent_asset_id
    string    **参数解释**：父资产id。
    **取值范围**：不涉及。
  root_asset_id
    string    **参数解释**：根资产id。
    **取值范围**：不涉及。
  api_version
    string    **参数解释**：资产API版本。
    **取值范围**：v1,v2。
  asset_name
    string    **参数解释**：资产名称。
    **取值范围**：不涉及。
  asset_group_id
    string    **参数解释**：需要加入的资产组id。
    **取值范围**：0-36位字符，已存在的组id。
  workspace_id
    string    **参数解释**：工作空间ID，[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。]未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
    **取值范围**：1-32位字母，数字。
  asset_type
    string    **参数解释**：资产类型。
    **取值范围**：枚举值：
    - TEMPLATE: 模板资产
    - DATASET: 数据集资产
    - WORKFLOW: 工作流资产
    - IMAGE: 镜像资产
    - ALGORITHM：算法资产
    - MODEL: 模型资产
    - DATASET_TEMPLATE: 数据集模板资产
  sub_asset_type
    string    **参数解释**：资产子类型。
    **取值范围**：不涉及。
  asset_desc
    string    **参数解释**：资产描述。
    **取值范围**：不涉及。
  asset_code
    string    **参数解释**：资产code。
    **取值范围**：1-60字符，英文字母，数字，中划线，下划线，点。
  asset_version
    string    **参数解释**：资产版本。
    **取值范围**：数字或格式为x.y.z，x,y,z为数字。
  tags.{*}.[N]
    array<string>    **参数解释**：资产tag。
    **约束限制**：不涉及。
  support_actions
    string    **参数解释**：资产支持的操作列表，例如监督微调:SFT,LORA微调:LORA,在线部署:ONLINE-DEPLOY,强化学习:AgenticRL。
    **约束限制**：不涉及。
  asset_location
    string    **参数解释**：资产文件存储地址,支持OBS（对象存储服务）协议的URL和相对路径。
    **取值范围**：0-1024位字符。
  actions.[N].action_type
    string    **参数解释**：资产action类型。
    **取值范围**：不涉及。
  actions.[N].action_dir
    string    **参数解释**：资产action配置文件地址。
    **取值范围**：不涉及。
  status
    string    **参数解释**：资产状态。
    **取值范围**：枚举值:
    - online: 上线
    - offline: 下线
    - waiting: 等待中
  dataset_usage
    string    **参数解释**：数据集用途。
    **取值范围**：1-40位字符。
  dataset_file_formats.[N]
    array<string>    **参数解释**：数据集存储格式，例如JSONL，TXT，MOBI，EPUB，DOCX，PDF。
    **约束限制**：1-40位字符。
  dataset_type
    string    **参数解释**：数据集模态划分，如音频，图像，视频。
    **取值范围**：1-40位字符。
  dataset_sub_type
    string    **参数解释**：数据集模态细分值，如语义分割。
    **取值范围**：1-40位字符。
  dataset_schema_format
    string    **参数解释**：数据集逻辑规范，如盘古格式。
    **取值范围**：1-40位字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "asset_code": "Pangu-AIKits-ImageSearch-Large-Tagging",
  "asset_desc": "Pangu-AI Kits-ImageSearch-Large-Tagging模型在MA Studio上首次支持。",
  "asset_location": "Pangu-AIKits-ImageSearch-Large-Tagging/0.1.7/models",
  "asset_name": "Pangu-AIKits-ImageSearch-Large-Tagging",
  "asset_type": "ImageSearch",
  "asset_version": "0.1.7",
  "sub_asset_type": ""
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
