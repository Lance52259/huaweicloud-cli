# BatchDeleteProviders

批量移除供应商关联，当全部成功时返回200，部分成功时返回207。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/ai-agents/model-groups/{{group_id}}/providers/batch-delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    path    模型组id。
  --provider_ids.[N]
    required    array<string>    body    供应商id列表。
```

## 请求示例

1. 执行 `hcloud Workspace BatchDeleteProviders --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace BatchDeleteProviders --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "provider_ids": [
      {}
    ]
  },
  "path": {
    "group_id": "value"
  }
}
```

```bash
hcloud Workspace BatchDeleteProviders --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  deleted_count
    integer    成功解绑数量。
  failed_count
    integer    失败数量。
  failed_details.[N].provider_id
    string    供应商id。
  failed_details.[N].error_code
    string    错误码。
  failed_details.[N].error_msg
    string    错误信息。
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
### 成功响应示例（HTTP 207）

```json
{
  "deleted_count": 2,
  "failed_count": 0,
  "failed_details": [
    {
      "error_code": "WKS.00312004",
      "error_msg": "Provider group association already exists",
      "provider_id": "provider-uuid-002"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
