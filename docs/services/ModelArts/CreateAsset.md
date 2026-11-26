# CreateAsset

创建资产接口用于在ModelArts平台上创建一个新的资产，支持创建独立资产或基于父资产派生新版本，并支持加入已有资产组进行版本管理。
该接口适用于以下场景：当用户需要将自定义模型、数据集、算子等资产上传至平台并进行统一管理时，可以通过此接口创建资产。使用该接口的前提条件是用户已具备项目访问权限，并已准备好资产的元数据信息及存储路径。平台将在校验资产类型、版本唯一性及数据合法性后，将资产添加到资产列表中并返回资产ID。若资产信息不完整、版本冲突或用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/assets`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Storage-Token
    optional    string    header    **参数解释**： OBS属主租户token。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --workspace_id
    optional    string    query    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
  --asset_version
    required    string    body    **参数解释**：资产版本号。
    **约束限制**：0-99数字字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --actions.[N].action_dir
    optional    string    body    **参数解释**：资产action配置文件地址。
    **约束限制**：0-32位字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --actions.[N].action_type
    optional    string    body    **参数解释**：资产action类型。
    **约束限制**：0-32位字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --api_version
    optional    string    body    **参数解释**：资产API版本，固定v2。
    **约束限制**：固定v2。
    **取值范围**：v2。
    **默认取值**：v2。
  --asset_capabilities.[N]
    optional    array<string>    body    **参数解释**：资产能力，为自由文本字符串列表(非严格枚举)。推荐使用以下约定值：例如TextGeneration,ImageUnderstanding,ImageGeneration,VideoGeneration,Other。
    **约束限制**：每个元素1-40位字符，仅支持英文字母、数字、下划线和中划线；最多10个元素。
  --asset_code
    optional    string    body    **参数解释**：资产code。
    **约束限制**：1-60字符，英文字母，数字，中划线，下划线，点。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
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
  --asset_group_id
    optional    string    body    **参数解释**：需要加入的资产组id。
    **约束限制**：1-36位字符，已存在的组id。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --asset_location
    optional    string    body    **参数解释**：资产文件存储地址,支持OBS（对象存储服务）协议的URL和相对路径。
    **约束限制**：0-1024位字符。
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
  --asset_source
    optional    string    body    **参数解释**：用户资产来源。
    **约束限制**：不涉及。
    **取值范围**：枚举值：
    - Publish：发布
    - Import：导入
    **默认取值**：不涉及。
  --asset_source_type
    optional    string    body    **参数解释**：用户资产来源类型。
    **约束限制**：不涉及。
    **取值范围**：枚举值：
    - preset_train：预训练
    - custom_train：用户训练
    - AgenticRL：强化学习
    - DATA_CLEANING：数据清洗
    - DATA_IMPORT：数据导入
    - DATA_ANNOTATION：数据标注
    **默认取值**：不涉及。
  --asset_type
    optional    string    body    **参数解释**：资产类型。
    **约束限制**：当不传parent_asset_id时必填。
    **取值范围**：枚举值:
    - MODEL: 模型资产
    - TEMPLATE: 模板资产
    - DATASET: 数据集资产
    - WORKFLOW: 工作流资产
    - IMAGE: 镜像资产
    - ALGORITHM：算法资产
    - DATASET_TEMPLATE: 数据集模板资产
    - DATA_OPERATOR：算子镜像资产
    **默认取值**：不涉及。
  --data_source_id
    optional    string    body    **参数解释**：数据集资产数据源的ID。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --dataset_file_formats.[N]
    optional    array<string>    body    **参数解释**：数据集存储格式，例如JSONL，TXT，MOBI，EPUB，DOCX，PDF。
    **约束限制**：0-40位字符。
  --dataset_schema_format
    optional    string    body    **参数解释**：数据集逻辑规范，如盘古格式。
    **约束限制**：1-40位字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --dataset_sub_type
    optional    string    body    **参数解释**：数据集模态细分值，如语义分割。
    **约束限制**：1-40位字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --dataset_type
    optional    string    body    **参数解释**：数据集模态划分，如音频，图像，视频。
    **约束限制**：1-40位字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --dataset_usage
    optional    string    body    **参数解释**：数据集用途。
    **约束限制**：1-40位字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --import_file_source
    optional    string    body    **参数解释**：导入文件来源。
    **约束限制**：数据集资产导入时需要。
    **取值范围**：枚举值:
    - OBS: 从OBS导入
    - LOCAL: 从本地导入
    **默认取值**：不涉及。
  --parent_asset_id
    optional    string    body    **参数解释**：父资产id。
    **约束限制**：1-36位字符，英文字母，数字，中划线。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --source_job_id
    optional    string    body    **参数解释**：模型来源作业的ID。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --source_job_name
    optional    string    body    **参数解释**：模型来源作业的名称。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --source_operation
    optional    string    body    **参数解释**：模型来源于哪个操作。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --status
    optional    string    body    **参数解释**：资产状态。
    **约束限制**：不涉及。
    **取值范围**：枚举值:
    - online: 上线
    - offline: 下线
    - waiting: 等待中
    **默认取值**：不涉及。
  --support_actions.[N]
    optional    array<string>    body    **参数解释**：资产支持的操作列表，例如监督微调:SFT,LORA微调:LORA,在线部署:ONLINE-DEPLOY,强化学习:AgenticRL。
    **约束限制**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts CreateAsset --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreateAsset --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "actions": [
      {
        "action_dir": "string",
        "action_type": "string"
      }
    ],
    "api_version": "string",
    "asset_capabilities": [
      {}
    ],
    "asset_code": "string",
    "asset_desc": "string",
    "asset_group_desc": "string",
    "asset_group_id": "string",
    "asset_location": "string",
    "asset_name": "string",
    "asset_series": "DeepSeek,Qwen,Wan,GPT,Llama,GLM,ERNIE,Mistral,Kimi,Other",
    "asset_source": "Publish",
    "asset_source_type": "preset_train",
    "asset_type": "MODEL",
    "asset_version": "string",
    "data_source_id": "string",
    "dataset_file_formats": [
      {}
    ],
    "dataset_schema_format": "ALPACA",
    "dataset_sub_type": "PLAIN_TXT",
    "dataset_type": "AUDIO",
    "dataset_usage": "GENERAL",
    "import_file_source": "OBS",
    "parent_asset_id": "string",
    "source_job_id": "string",
    "source_job_name": "string",
    "source_operation": "string",
    "status": "online",
    "support_actions": [
      {}
    ]
  },
  "path": {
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
hcloud ModelArts CreateAsset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  asset_id
    string    **参数解释**：资产id。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "asset_id": "0c2098ebae80d3e22f31c011e23a97cd"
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
