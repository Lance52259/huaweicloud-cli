# ListAssetOperationRecords

查询资产操作记录列表接口用于在ModelArts平台上分页查询资产的操作记录信息。
该接口适用于以下场景：当用户需要检索和审计资产的操作执行历史时，可以通过此接口按多种条件筛选并分页查询操作记录。使用该接口的前提条件是用户已具备项目访问权限。若用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/assets/operation-records`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --asset_code
    optional    string    query    **参数解释**：资产code。
    **约束限制**：1-64位字符串。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --asset_id
    optional    string    query    **参数解释**：资产ID。
    **约束限制**：1-64位字符串。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --is_deleted
    optional    boolean    query    **参数解释**：任务是否删除。
    **约束限制**：不涉及。
    **取值范围**：true,false。
    **默认取值**：不涉及。
  --job_id
    optional    string    query    **参数解释**：关联任务ID。
    **约束限制**：1-64位字符串。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --job_name
    optional    string    query    **参数解释**：关联任务名称。
    **约束限制**：1-128位字符串。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --job_status
    optional    string    query    **参数解释**：关联任务状态。
    **约束限制**：1-40位字符串。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --job_type
    optional    string    query    **参数解释**：作业类型。
    **约束限制**：1-40位字符串。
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
  --record_id
    optional    string    query    **参数解释**：操作记录ID。
    **约束限制**：1-64位字符串。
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
  --user_id
    optional    string    query    **参数解释**：操作用户ID。
    **约束限制**：1-36位字符串。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --user_name
    optional    string    query    **参数解释**：操作用户的用户名。
    **约束限制**：1-128位字符串。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --workspace_id
    optional    string    query    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts ListAssetOperationRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListAssetOperationRecords --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_code": "value",
    "asset_id": "value",
    "is_deleted": true,
    "job_id": "value",
    "job_name": "value",
    "job_status": "value",
    "job_type": "value",
    "limit": 1,
    "offset": 1,
    "record_id": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "user_id": "value",
    "user_name": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts ListAssetOperationRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释**：操作记录总数。
  data.[N].record_id
    string    **参数解释**：操作记录ID。
    **取值范围**：不涉及。
  data.[N].project_id
    string    **参数解释**：华为云项目ID，获取方法请参见[获取项目ID和名称](modelarts_03_0147.xml)。
    **取值范围**：不涉及。
  data.[N].workspace_id
    string    **参数解释**：工作空间ID，[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。]未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
    **取值范围**：不涉及。
  data.[N].job_type
    string    **参数解释**：作业类型。
    **取值范围**：枚举值:
    - PRETRAIN: 预训练
    - SFT: 全量微调
    - RFT: 强化微调
    - RLHF: 强化学习
    - QUANTIZATION: 量化
    - MANUAL-EVALUATION: 人工评测
    - AUTO-EVALUATION: 自动评测
    - ONLINE-DEPLOY: 在线部署
    - EDGE-DEPLOY: 边缘部署
    - LORA: LoRA微调
    - QLORA: Q-LoRA微调
    - DATA-CLEANING: 数据清洗
    - DATA-IMPORT: 数据导入
    - DATA-ANNOTATION: 数据标注
  data.[N].job_id
    string    **参数解释**：关联任务ID。
    **取值范围**：不涉及。
  data.[N].job_name
    string    **参数解释**：关联任务名称。
    **取值范围**：不涉及。
  data.[N].job_status
    string    **参数解释**：关联任务状态。
    **取值范围**：枚举值:
    - INIT: 初始化
    - RUNNING: 运行中
    - STOPPED: 已停止
    - FAILED: 失败
    - SUCCEED: 成功
    - DELETED: 已删除
  data.[N].user_id
    string    **参数解释**：操作用户ID。
    **取值范围**：不涉及。
  data.[N].user_name
    string    **参数解释**：操作用户的用户名。
    **取值范围**：不涉及。
  data.[N].asset_id
    string    **参数解释**：资产ID。
    **取值范围**：不涉及。
  data.[N].service
    string    **参数解释**：来源服务。
    **取值范围**：不涉及。
  data.[N].asset_code
    string    **参数解释**：资产编码。
    **取值范围**：不涉及。
  data.[N].asset_name
    string    **参数解释**：资产名称，支持英文字母，数字，中划线，下划线，点，空格，中文汉字。
    **取值范围**：不涉及。
  data.[N].asset_version
    string    **参数解释**：资产版本。
    **取值范围**：不涉及。
  data.[N].created_at
    string    **参数解释**：操作记录创建时间。
  data.[N].updated_at
    string    **参数解释**：操作记录更新时间。
  data.[N].is_deleted
    boolean    **参数解释**：任务是否删除（true: 已删除，false: 未删除）。
    **取值范围**：不涉及。
  data.[N].details
    string    **参数解释**：服务操作详情。
    **取值范围**：不涉及。
  data.[N].record_extend_message
    string    **参数解释**：预留扩展信息字段。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"total_count\": 123,\n    \"data\": [\n        {\n            \"record_id\": 123,\n            \"project_id\": 645557852222222222222222222,\n            \"workspace_id\": 0,\n            \"job_type\": \"SFT\",\n            \"job_id\": 123,\n            \"job_name\": \"test\",\n            \"job_status\": \"INIT\",\n            \"user_name\": \"test\",\n            \"asset_id\": 123,\n            \"service\": \"Dateset\",\n            \"asset_code\": 123,\n            \"asset_name\": \"test\",\n            \"asset_version\": 1,\n            \"created_at\": \"2022-11-09 16:37:24\",\n            \"updated_at\": \"2022-11-09 16:37:24\",\n            \"is_deleted\": false,\n            \"details\": \"xxx\",\n            \"record_extend_message\": \"xxx\"\n        }\n    ]\n}"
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
