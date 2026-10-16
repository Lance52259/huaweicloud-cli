# ShowDomainDetail

查询防护域名

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`GET /v1/edgesec/configuration/domains/{{domain_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    防护域名id
```

## 请求示例

```bash
hcloud EdgeSec ShowDomainDetail --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_time
    integer    创建域名的时间
  description
    string    域名描述
  domain_name
    string    域名
  enterprise_project_id
    string    企业项目id
  id
    string    域名id
  policy_id
    string    策略id
  protect_status
    string    - 防护状态:
    - 防护中：on
    - 未防护：off
  update_time
    integer    更新域名的时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 0,
  "description": "string",
  "domain_name": "string",
  "enterprise_project_id": "string",
  "id": "string",
  "policy_id": "string",
  "protect_status": "string",
  "update_time": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
