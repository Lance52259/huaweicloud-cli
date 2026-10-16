# AddDomainName

增加域名

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/domainname`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --certificate_id
    required    string    body    SCM服务的证书ID
  --domain_name
    required    string    body    域名，只能由字母、数字、中划线、星号组成， 星号只能在开头，中划线不能在开头或末 尾，至少包含两个字符串，单个字符串不 超过63个字符，字符串间以点分割，且总 长度不超过100个字符。例如： example.com 或 *.example.com。
```

## 请求示例

```bash
hcloud SWR AddDomainName --cli-profile=profileName --project_id=value --instance_id=value --certificate_id=value --domain_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  domain_name_info.uid
    string    域名ID
  domain_name_info.domain_id
    string    租户ID
  domain_name_info.project_id
    string    项目ID
  domain_name_info.instance_id
    string    实例ID
  domain_name_info.type
    string    域名类型(default/custom)
  domain_name_info.domain_name
    string    域名，只能由字母、数字、中划线、星号组成， 星号只能在开头，中划线不能在开头或末 尾，至少包含两个字符串，单个字符串不 超过63个字符，字符串间以点分割，且总 长度不超过100个字符。例如： example.com 或 *.example.com。
  domain_name_info.certificate_id
    string    SCM服务的证书ID
  domain_name_info.created_at
    string    增加域名的时间
  domain_name_info.updated_at
    string    更新域名的时间
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "domain_name_info": {
    "certificate_id": "scs17",
    "created_at": "2025-05-22T20:28:30.467856+08:00",
    "domain_id": "xxxx",
    "domain_name": "test.myhuaweicloud.com",
    "instance_id": "f33480c6-3174-11f0-a271-0255ac1018a6",
    "project_id": "xxxx",
    "type": "custom",
    "uid": "42892305-c7a8-4206-9b94-ad5e47aaca15",
    "updated_at": "2025-05-22T20:28:30.467857+08:00"
  }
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
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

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
