# ShowServiceContract

本接口用于查询使用工作流时同意的服务协议。该函数具有幂等性。

- 云服务：DWR（DWR）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/workflow-agreements`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type
    required    string    query    服务协议名称
    使用公共Action的免责声明协议: use_public_action_privacy_statement
    注册公共Action的免责声明协议: register_public_action_privacy_statement
```

## 请求示例

```bash
hcloud DWR ShowServiceContract/v3 --cli-profile=profileName --project_id=value --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agreement_type
    string    服务协议类型,默认为use_public_action_privacy_statement。
  create_time
    string    同意时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"HTTP/1.1 200 OK\nDate: Thu, 27 Aug 2020 12:38:10 GMT\nContent-Length: 0\nX-Request-ID: 6a63a18b8bab40ffb71ebd9cb80d0085\n\n{\n    \"agreement_type\": \"\u003ctype\u003e\",\n    \"create_time\": \"\u003ctime\u003e\"\n}\n"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
