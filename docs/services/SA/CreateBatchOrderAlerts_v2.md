# CreateBatchOrderAlerts

告警转事件

- 云服务：SA（SA）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/alerts/batch-order`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    ID of workspace
  --event_content.handle_status
    optional    string    body    状态
  --ids.[N]
    optional    array<string>    body    转事件的ID列表
  --incident_content.attachment_list.[N]
    optional    array<string>    body    附件列表
  --incident_content.description
    optional    string    body    Id value
  --incident_content.evidence_list.[N]
    optional    array<string>    body    证据列表
  --incident_content.incident_type.category
    optional    string    body    Id value
  --incident_content.incident_type.id
    optional    string    body    Id value
  --incident_content.incident_type.incident_type
    optional    string    body    Id value
  --incident_content.incident_type.layoutId
    optional    string    body    Id value
  --incident_content.note_list.[N]
    optional    array<string>    body    评论列表
  --incident_content.title
    optional    string    body    事件名称
  --incident_content.type_category
    optional    string    body    事件类型
  --incident_id
    optional    string    body    事件id
  --marked_evidence
    optional    boolean    body    标记为证据
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SA CreateBatchOrderAlerts/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SA CreateBatchOrderAlerts/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "event_content": {
      "handle_status": "关闭"
    },
    "ids": [
      {}
    ],
    "incident_content": {
      "attachment_list": [
        {}
      ],
      "description": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "evidence_list": [
        {}
      ],
      "incident_type": {
        "category": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "incident_type": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "layoutId": "909494e3-558e-46b6-a9eb-07a8e18ca62f"
      },
      "note_list": [
        {}
      ],
      "title": "xxx",
      "type_category": "xxx"
    },
    "incident_id": "909494e3-558e-46b6-a9eb-07a8e18ca621",
    "marked_evidence": false
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SA CreateBatchOrderAlerts/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    Id value
  data
    string    -
  data.error_ids
    array    失败id
  data.success_ids
    array    成功败id
  message
    string    Error message
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
  "data": {
    "error_ids": [
      "909494e3-558e-46b6-a9eb-07a8e18ca62f"
    ],
    "success_ids": [
      "909494e3-558e-46b6-a9eb-07a8e18ca62f"
    ]
  },
  "message": "Error message"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "CSB.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
