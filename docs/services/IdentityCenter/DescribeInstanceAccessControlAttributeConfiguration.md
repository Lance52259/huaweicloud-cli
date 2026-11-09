# DescribeInstanceAccessControlAttributeConfiguration

返回已配置为与指定IAM Identity Center实例的基于属性的访问控制（ABAC）一起使用的IAM Identity Center身份存储属性列表。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`GET /v1/instances/{{instance_id}}/access-control-attribute-configuration`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --instance_id
    required    string    path    IAM Identity Center实例的全局唯一标识符（ID）
```

## 请求示例

```bash
hcloud IdentityCenter DescribeInstanceAccessControlAttributeConfiguration --cli-profile=profileName --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_access_control_attribute_configuration
    string    已添加到ABAC配置的IAM Identity Center身份源属性的列表
  instance_access_control_attribute_configuration.access_control_attributes.[N].key
    string    与您的身份源中的身份关联的属性的名称
  instance_access_control_attribute_configuration.access_control_attributes.[N].value
    string    用于将指定属性映射到身份源的值
  instance_access_control_attribute_configuration.access_control_attributes.[N].value.source.[N]
    array<string>    用于将指定属性映射到身份源的值
  status
    string    ABAC属性配置的状态
  status_reason
    string    提供有关指定属性的当前状态的更多详细信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_access_control_attribute_configuration": {
    "access_control_attributes": [
      {
        "key": "email",
        "value": {
          "source": [
            "${path:emails[primary eq true].value}"
          ]
        }
      },
      {
        "key": "displayName",
        "value": {
          "source": [
            "${path:displayName}"
          ]
        }
      }
    ]
  },
  "status": "ENABLED",
  "status_reason": null
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
