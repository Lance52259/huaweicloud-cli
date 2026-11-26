# ListAsset

查询资产列表接口用于在ModelArts平台上查询指定项目下的资产列表。
该接口适用于以下场景：当用户需要在资产管理浏览、检索和管理资产时，可以通过此接口按需筛选所需资产。使用该接口的前提条件是用户已具备项目访问权限。平台将根据传入的查询条件返回符合条件的资产详情列表及总数。若请求参数格式错误或用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/assets`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --asset_capabilities
    optional    array<string>    query    **参数解释**：资产能力，为自由文本字符串列表(非严格枚举)。推荐使用以下约定值：例如TextGeneration,ImageUnderstanding,ImageGeneration,VideoGeneration,AgenticRL,Other。
    **约束限制**：每个元素为1-40位字符；最多10个元素。
  --asset_code
    optional    string    query    **参数解释**：资产编码。
    **约束限制**：1-60字母，数字，中划线，下划线，点。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --asset_group_id
    optional    string    query    **参数解释**：资产归属的资产组id，带有该字段将在同一个资产库中所有版本进行条件筛选，否则会筛选所有资产库中的主版本。
    **约束限制**：1-36字母数字，下划线，中划线。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --asset_ids
    optional    array<string>    query    **参数解释**：资产id。
    **约束限制**：0-100个。
  --asset_name
    optional    string    query    **参数解释**：资产名称,支持英文字母，数字，中划线，下划线，点，空格，中文汉字。
    **约束限制**：1-128位字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --asset_scenes
    optional    array<string>    query    **参数解释**：资产场景，如DeepThinking。
    **约束限制**：不涉及。
  --asset_series
    optional    string    query    **参数解释**：资产品牌，例如DeepSeek,Qwen,Wan,GPT,Llama,GLM,ERNIE,Mistral,Kimi,Other。
    **约束限制**：不涉及。
    **取值范围**：0-100位。
    **默认取值**：不涉及。
  --asset_source
    optional    string    query    **参数解释**：资产来源。
    **约束限制**：不涉及。
    **取值范围**：枚举值:
    - Preset: 预置资产
    - Publish: 用户发布资产
    - Import: 用户导入资产
    **默认取值**：不涉及。
  --asset_source_type
    optional    string    query    **参数解释**：用户资产来源。
    **约束限制**：1-60位字符，英文字母，数字，下划线、中划线。
    **取值范围**：preset_train：精调，custom_train：自定义训练，AgenticRL：强化学习。
    **默认取值**：不涉及。
  --asset_type
    optional    array<string>    query    **参数解释**: 资产类型。
    **约束限制**: 枚举值:
    - MODEL: 模型资产
    - TEMPLATE: 模板资产
    - DATASET: 数据集资产
    - WORKFLOW: 工作流资产
    - IMAGE: 镜像资产
    - ALGORITHM: 算法资产
    - DATASET_TEMPLATE: 数据集模板资产
    - DATA_OPERATOR: 算子镜像资产
    **默认取值**: 不涉及。
  --asset_version
    optional    string    query    **参数解释**：资产版本。
    **约束限制**：数字或格式为x.y.z，x,y,z为数字。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --creator
    optional    string    query    **参数解释**：资产创建者。
    **约束限制**：1-512位字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --data_source_id
    optional    string    query    **参数解释**：数据源的ID信息。
    **约束限制**：1-40位字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --dataset_file_formats
    optional    array<string>    query    **参数解释**：数据集存储格式，例如JSONL，TXT，MOBI，EPUB，DOCX，PDF。
    **约束限制**：不涉及。
  --dataset_schema_format
    optional    string    query    **参数解释**：数据集逻辑规范，如盘古格式。
    **约束限制**：1-40位字符，英文字母，数字，下划线，中划线。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --dataset_sub_type
    optional    string    query    **参数解释**：数据集模态细分值，如语义分割。
    **约束限制**：1-40位字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --dataset_type
    optional    string    query    **参数解释**：数据集模态划分，如音频，图像，视频。
    **约束限制**：1-40位字符，英文字母，数字，下划线，中划线。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --dataset_usage
    optional    string    query    **参数解释**：数据集用途，例如 GENERAL：通用数据集、EVAL：评测集。
    **约束限制**：1-40位字符，英文字母，数字，下划线，中划线。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --filter_all_version
    optional    boolean    query    **参数解释**：是否过滤所有版本。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：false。
  --is_deleted
    optional    boolean    query    **参数解释**：是否返回软删除的资产。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：false。
  --is_mine
    optional    boolean    query    **参数解释**：过滤我创建的资产，boolean类型，取值true：查询我创建的资产，取值false：查询所有资产。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --limit
    optional    integer    query    **参数解释**：限制量，单次查询总量，必须由数字组成。
    **约束限制**：不涉及。
    **取值范围**：1-1000。
    **默认取值**：100。
  --offset
    optional    integer    query    **参数解释**：偏移量，查询起始偏移，必须由数字组成。
    **约束限制**：不涉及。
    **取值范围**0-100000000。
    **默认取值**：0。
  --parent_asset_id
    optional    string    query    **参数解释**：父资产id。
    **约束限制**：1-36个字符，英文字母，数字，中划线，下划线。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --root_asset_id
    optional    string    query    **参数解释**：根资产id。
    **约束限制**：1-36个字符，英文字母，数字，中划线，下划线。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --sort_dir
    optional    string    query    **参数解释**：排序方向。
    **约束限制**：不涉及。
    **取值范围**： 枚举值：
    - ASC: 升序
    - DESC: 降序。
    **默认取值**：DESC。
  --sort_key
    optional    string    query    **参数解释**：排序字段。
    **约束限制**：不涉及。
    **取值范围**：枚举值：
    - created_at: 创建时间
    - updated_at: 更新时间。
    **默认取值**：created_at。
  --status
    optional    string    query    **参数解释**：资产状态。
    **约束限制**：不涉及。
    **取值范围**：枚举值:
    - online: 上线
    - offline: 下线
    - waiting: 等待中
    **默认取值**：不涉及。
  --support_actions
    optional    array<string>    query    **参数解释**：资产支持的操作列表，例如SFT：监督微调，LORA微调:LORA，在线部署：ONLINE-DEPLOY，强化学习：AgenticRL。
    **约束限制**：每个元素1-30位字符，英文字母，数字，下划线，中划线；最多10个元素。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tag
    optional    array<string>    query    **参数解释**：检索资产时的标签，根据不同资产类型，条件可能不同。
    - 需要匹配一个key对应一个value时格式为key=value
    - 需要匹配一个key对应多个value中的任意一个时格式为key=value1|value2|value3
    - 需要匹配多个条件同时满足时key1=value1,key2=value2
    - 如果需要实现模糊匹配格式为key1%=value2（右匹配）key2=%value2（左匹配）
    **约束限制**：不涉及。
  --tag_mode
    optional    string    query    **参数解释**：tag组合方式
    **约束限制**：不涉及。
    **取值范围**：and：与，or：或。
    **默认取值**：and。
  --with_actions
    optional    boolean    query    **参数解释**：列表查询是否包含action。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --workspace_id
    optional    string    query    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts ListAsset --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListAsset --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_capabilities": [
      "value1"
    ],
    "asset_code": "value",
    "asset_group_id": "value",
    "asset_ids": [
      "value1"
    ],
    "asset_name": "value",
    "asset_scenes": [
      "value1"
    ],
    "asset_series": "value",
    "asset_source": "value",
    "asset_source_type": "value",
    "asset_type": [
      "value1"
    ],
    "asset_version": "value",
    "creator": "value",
    "data_source_id": "value",
    "dataset_file_formats": [
      "value1"
    ],
    "dataset_schema_format": "value",
    "dataset_sub_type": "value",
    "dataset_type": "value",
    "dataset_usage": "value",
    "filter_all_version": true,
    "is_deleted": true,
    "is_mine": true,
    "limit": 1,
    "offset": 1,
    "parent_asset_id": "value",
    "root_asset_id": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "support_actions": [
      "value1"
    ],
    "tag": [
      "value1"
    ],
    "tag_mode": "value",
    "with_actions": true,
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts ListAsset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释**：符合条件的资产总数量。
    **取值范围**：不涉及。
  data.[N].asset_id
    string    **参数解释**：资产id。
    **取值范围**：不涉及。
  data.[N].parent_asset_id
    string    **参数解释**：父资产id。
    **取值范围**：不涉及。
  data.[N].root_asset_id
    string    **参数解释**：根资产id。
    **取值范围**：不涉及。
  data.[N].api_version
    string    **参数解释**：资产API版本。
    **取值范围**：v1,v2。
  data.[N].asset_name
    string    **参数解释**：资产名称。
    **取值范围**：不涉及。
  data.[N].asset_group_id
    string    **参数解释**：需要加入的资产组id。
    **取值范围**：0-36位字符，已存在的组id。
  data.[N].workspace_id
    string    **参数解释**：工作空间ID，[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。]未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
    **取值范围**：1-32位字母，数字。
  data.[N].asset_type
    string    **参数解释**：资产类型。
    **取值范围**：枚举值：
    - TEMPLATE: 模板资产
    - DATASET: 数据集资产
    - WORKFLOW: 工作流资产
    - IMAGE: 镜像资产
    - ALGORITHM：算法资产
    - MODEL: 模型资产
    - DATASET_TEMPLATE: 数据集模板资产
  data.[N].sub_asset_type
    string    **参数解释**：资产子类型。
    **取值范围**：不涉及。
  data.[N].asset_desc
    string    **参数解释**：资产描述。
    **取值范围**：不涉及。
  data.[N].asset_code
    string    **参数解释**：资产code。
    **取值范围**：1-60字符，英文字母，数字，中划线，下划线，点。
  data.[N].asset_version
    string    **参数解释**：资产版本。
    **取值范围**：数字或格式为x.y.z，x,y,z为数字。
  data.[N].tags.{*}.[N]
    array<string>    **参数解释**：资产tag。
    **约束限制**：不涉及。
  data.[N].support_actions
    string    **参数解释**：资产支持的操作列表，例如监督微调:SFT,LORA微调:LORA,在线部署:ONLINE-DEPLOY,强化学习:AgenticRL。
    **约束限制**：不涉及。
  data.[N].asset_location
    string    **参数解释**：资产文件存储地址,支持OBS（对象存储服务）协议的URL和相对路径。
    **取值范围**：0-1024位字符。
  data.[N].actions.[N].action_type
    string    **参数解释**：资产action类型。
    **取值范围**：不涉及。
  data.[N].actions.[N].action_dir
    string    **参数解释**：资产action配置文件地址。
    **取值范围**：不涉及。
  data.[N].status
    string    **参数解释**：资产状态。
    **取值范围**：枚举值:
    - online: 上线
    - offline: 下线
    - waiting: 等待中
  data.[N].dataset_usage
    string    **参数解释**：数据集用途。
    **取值范围**：1-40位字符。
  data.[N].dataset_file_formats.[N]
    array<string>    **参数解释**：数据集存储格式，例如JSONL，TXT，MOBI，EPUB，DOCX，PDF。
    **约束限制**：1-40位字符。
  data.[N].dataset_type
    string    **参数解释**：数据集模态划分，如音频，图像，视频。
    **取值范围**：1-40位字符。
  data.[N].dataset_sub_type
    string    **参数解释**：数据集模态细分值，如语义分割。
    **取值范围**：1-40位字符。
  data.[N].dataset_schema_format
    string    **参数解释**：数据集逻辑规范，如盘古格式。
    **取值范围**：1-40位字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "asset_code": "Pangu-AIKits-ImageSearch-Large-Tagging",
      "asset_desc": "Pangu-AI Kits-ImageSearch-Large-Tagging模型在MA Studio上首次支持。",
      "asset_location": "Pangu-AIKits-ImageSearch-Large-Tagging/0.1.7/models",
      "asset_name": "Pangu-AIKits-ImageSearch-Large-Tagging",
      "asset_type": "ImageSearch",
      "asset_version": "0.1.7",
      "sub_asset_type": ""
    },
    {
      "asset_code": "Pangu-AIKits-ImageSearch-Large-Tagging",
      "asset_location": "Pangu-AIKits-ImageSearch-Large-Tagging/0.1.7/models",
      "asset_name": "Pangu-AIKits-ImageSearch-Large-Tagging",
      "asset_type": "ImageSearch",
      "asset_version": "0.1.7",
      "sub_asset_type": ""
    },
    {
      "asset_code": "Pangu-AIKits-ImageSearch-Large-Tagging",
      "asset_desc": "Pangu-AI Kits-ImageSearch-Large-Tagging模型在MA Studio上首次支持。",
      "asset_location": "Pangu-AIKits-ImageSearch-Large-Tagging/0.1.7/models",
      "asset_name": "Pangu-AIKits-ImageSearch-Large-Tagging",
      "asset_type": "ImageSearch",
      "asset_version": "0.1.7",
      "sub_asset_type": ""
    }
  ],
  "total_count": 100000000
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
