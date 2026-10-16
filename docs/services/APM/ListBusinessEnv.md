# ListBusinessEnv

查询所选Region下设置了URL跟踪的环境列表。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/transaction/business-env`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-business-id
    required    integer    header    应用id。
  --business_id
    required    integer    body    应用id。
  --end_time
    optional    string    body    结束时间。
  --region
    optional    string    body    region英文名称。
  --start_time
    optional    string    body    开始时间。
```

## 请求示例

1. 执行 `hcloud APM ListBusinessEnv --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM ListBusinessEnv --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "business_id": 1,
    "end_time": "value",
    "region": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud APM ListBusinessEnv --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  env_entry_list.[N].env_id
    integer    环境id。
  env_entry_list.[N].env_name
    string    环境名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "env_entry_list": [
    {
      "env_id": 48,
      "env_name": "apm-api:cn-east-204-az1"
    },
    {
      "env_id": 51,
      "env_name": "config-web:cn-east-204"
    },
    {
      "env_id": 52,
      "env_name": "lubanops-web:cn-east-204"
    },
    {
      "env_id": 295,
      "env_name": "lubanops-api:cn-east-204"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
