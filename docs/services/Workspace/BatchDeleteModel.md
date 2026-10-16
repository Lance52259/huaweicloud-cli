# BatchDeleteModel

批量删除模型（支持部分失败）。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/ai-agents/model-providers/{{provider_id}}/models/batch-delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --provider_id
    required    string    path    供应商id。
  --model_ids.[N]
    required    array<string>    body    模型id列表。
```

## 请求示例

1. 执行 `hcloud Workspace BatchDeleteModel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace BatchDeleteModel --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "model_ids": [
      {}
    ]
  },
  "path": {
    "provider_id": "value"
  }
}
```

```bash
hcloud Workspace BatchDeleteModel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  deleted_count
    integer    删除数量。
  failed_count
    integer    失败数量。
  failed_details.[N].model_id
    string    模型id。
  failed_details.[N].reason
    string    失败原因。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "deleted_count": 2,
  "failed_count": 0,
  "failed_details": []
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
