# DeleteAgent

删除agent

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/apm-service/agent-mgr/delete-agent`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-business-id
    required    integer    header    应用id。
  --business_id
    required    integer    body    应用id。
  --instance_list.[N]
    required    array<integer>    body    实例列表。
  --region
    required    string    body    region英文名称。
```

## 请求示例

1. 执行 `hcloud APM DeleteAgent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM DeleteAgent --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "business_id": 1,
    "instance_list": [
      {}
    ],
    "region": "value"
  }
}
```

```bash
hcloud APM DeleteAgent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  delete_status
    integer    删除状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "delete_status": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
