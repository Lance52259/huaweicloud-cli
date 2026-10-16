# ShowEnvironmentVariableDetails

查看指定的环境变量的详情。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`GET /v1.0/apigw/env-variables/{{env_variable_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --env_variable_id
    required    string    path    环境变量的编号
```

## 请求示例

```bash
hcloud APIG ShowEnvironmentVariableDetails/v1 --cli-profile=profileName --env_variable_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  variable_value
    string    变量值
  env_id
    string    环境编号
  group_id
    string    API分组编号
  id
    string    环境变量编号
  variable_name
    string    变量名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "env_id": "cca3616a-f368-4b32-9064-b2a631cb3eeb",
  "group_id": "73c58022-f20d-495a-a188-85d718647f09",
  "id": "104185e5-3e8f-4c63-a7e5-ef4117bf870c",
  "variable_name": "address",
  "variable_value": "192.168.1.5"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
