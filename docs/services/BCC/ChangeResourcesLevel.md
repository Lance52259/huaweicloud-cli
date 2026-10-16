# ChangeResourcesLevel

手动更改资源的等级，可能会导致资源的合规结果发生变化

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{domain_id}}/resources/resource-level`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID
  --change_type
    required    string    body    change和recover两种枚举
  --resource_ids.[N]
    required    array<string>    body    resource_id的列表
  --resource_level_id
    optional    string    body    资源等级ID
```

## 请求示例

1. 执行 `hcloud BCC ChangeResourcesLevel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ChangeResourcesLevel --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "change_type": "value",
    "resource_ids": [
      {}
    ],
    "resource_level_id": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud BCC ChangeResourcesLevel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].id
    string    资源ID
  results.[N].result
    string    结果：succeed-成功，failed-失败
  results.[N].message
    string    错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "id": "0bc266cf-02c4-48fc-8868-7263b3ae944c",
      "message": null,
      "result": "succeed"
    }
  ]
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "BCC.00000006",
  "error_msg": "Failed to check input parameter. Error: not find resources info."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
