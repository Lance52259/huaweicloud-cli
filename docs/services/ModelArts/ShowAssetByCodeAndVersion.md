# ShowAssetByCodeAndVersion

通过资产编码和版本查询资产详情接口用于在ModelArts平台上根据asset_code和版本asset_version查询指定资产的详细信息。
该接口适用于以下场景：当用户已知资产编码和版本但无资产ID时，可以通过此接口获取资产的完整详情及可执行操作。使用该接口的前提条件是用户已具备项目访问权限，并已知目标资产的编码和版本号。平台将根据资产编码和版本查询并返回资产的详情信息。若资产不存在或用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/assets/{{asset_code}}/{{asset_version}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --asset_code
    required    string    path    **参数解释**：资产code。
    **约束限制**：1-60字符，英文字母，数字，中划线，下划线，点。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --asset_version
    required    string    path    **参数解释**：资产version。
    **约束限制**：数字或为格式x.y.z， x,y,z均为数字。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --asset_type
    optional    string    query    **参数解释**:资产类型。
    **约束限制**:不涉及。
    **取值范围**:不涉及。
    **默认取值**:MODEL。
  --workspace_id
    optional    string    query    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts ShowAssetByCodeAndVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ShowAssetByCodeAndVersion --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "asset_code": "value",
    "asset_version": "value",
    "project_id": "value"
  },
  "query": {
    "asset_type": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts ShowAssetByCodeAndVersion --cli-profile=profileName --cli-jsonInput=request.json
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
