# DeleteIndicator

删除指标（仅支持华东-上海一使用）

- 云服务：SA（SA）
- 接口版本：v2
- 请求方式：`DELETE /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/indicators`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    workspace id
  --batch_ids.[N]
    optional    array<string>    body    id list
```

## 请求示例

1. 执行 `hcloud SA DeleteIndicator/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SA DeleteIndicator/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "batch_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SA DeleteIndicator/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    Id value
  data
    string    -
  data.error_ids
    array    id list
  data.success_ids
    array    id list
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
