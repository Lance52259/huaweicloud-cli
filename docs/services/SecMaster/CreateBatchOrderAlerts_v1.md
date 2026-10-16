# CreateBatchOrderAlerts

告警转事件

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/alerts/batch-order`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --ids.[N]
    optional    array<string>    body    告警唯一UUID
  --incident_content.incident_type.category
    optional    string    body    事件类型父类
  --incident_content.incident_type.id
    optional    string    body    事件类型id
  --incident_content.incident_type.incident_type
    optional    string    body    事件类型子类
  --incident_content.title
    optional    string    body    事件名称
```

## 请求示例

1. 执行 `hcloud SecMaster CreateBatchOrderAlerts/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateBatchOrderAlerts/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ids": [
      {}
    ],
    "incident_content": {
      "incident_type": {
        "category": "value",
        "id": "value",
        "incident_type": "value"
      },
      "title": "value"
    }
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster CreateBatchOrderAlerts/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    错误信息
  data.error_ids.[N]
    array<string>    唯一UUID
  data.success_ids.[N]
    array<string>    唯一UUID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": {
    "error_ids": [
      "909494e3-558e-46b6-a9eb-07a8e18ca62f"
    ],
    "success_ids": [
      "909494e3-558e-46b6-a9eb-07a8e18ca62f"
    ]
  },
  "message": "message"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
