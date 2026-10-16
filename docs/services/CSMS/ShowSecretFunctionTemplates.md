# ShowSecretFunctionTemplates

获取凭据轮转函数模板。

- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`GET /v1/csms/function-templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --secret_sub_type
    required    string    query    凭据轮转账号类型。
    - SingleUser：单用户模式轮转
    - MultiUser：双用户模式轮转
  --secret_type
    required    string    query    凭据类型。
  --engine
    optional    string    query    数据库类型。凭据类型为RDS-FG时为必填参数，可传入mysql、postgresql、sqlserver。其余凭据类型不支持。
```

## 请求示例

```bash
hcloud CSMS ShowSecretFunctionTemplates --cli-profile=profileName --secret_sub_type=value --secret_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  function_templates
    string    凭据轮转函数模板。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "function_templates": "xxxxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
