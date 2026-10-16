# DeleteAssociatedResourceRule

通过指定setting_name和region_id来关闭指定的规则

- 云服务：TMS（TMS）
- 接口版本：v1
- 请求方式：`DELETE /v2/tms/associated-resources/rules/{{setting_name}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --setting_name
    required    string    path    规则的配置名称。
  --region_id
    required    array<string>    query    要关闭的规则所在的region集合。
```

## 请求示例

1. 执行 `hcloud TMS DeleteAssociatedResourceRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud TMS DeleteAssociatedResourceRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "setting_name": "value"
  },
  "query": {
    "region_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud TMS DeleteAssociatedResourceRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  errors.[N].error_code
    string    错误码
  errors.[N].error_msg
    string    错误消息
  errors.[N].setting_name
    string    规则的配置名称
  errors.[N].region_id
    string    region的ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "errors": [
    {
      "error_code": "string",
      "error_msg": "string",
      "region_id": "string",
      "setting_name": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
