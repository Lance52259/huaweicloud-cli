# ListApplications

查询应用程序列表。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`GET /v1/instances/{{instance_id}}/applications`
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
  --limit
    optional    integer    query    每个请求返回的最大结果数。
  --marker
    optional    string    query    分页标记
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IdentityCenter ListApplications --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenter ListApplications --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IdentityCenter ListApplications --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  applications.[N].application_urn
    string    应用程序URN
  applications.[N].application_provider_urn
    string    应用程序提供商URN
  applications.[N].assignment_config
    string    应用程序是否需要分配
  applications.[N].assignment_config.assignment_required
    boolean    应用程序是否需要分配
  applications.[N].created_date
    integer    应用程序创建时间
  applications.[N].description
    string    应用程序描述
  applications.[N].instance_urn
    string    IAM身份中心实例URN
  applications.[N].name
    string    应用程序显示名称
  applications.[N].portal_options
    string    门户选项设置
  applications.[N].portal_options.visible
    boolean    应用程序在门户是否可见
  applications.[N].portal_options.visibility
    string    应用程序在门户可见性
  applications.[N].portal_options.sign_in_options
    string    门户登录选项
  applications.[N].portal_options.sign_in_options.origin
    string    IAM身份中心跳转应用程序的方式
  applications.[N].portal_options.sign_in_options.application_url
    string    接受应用程序身份验证请求的Url
  applications.[N].status
    string    应用程序状态
  applications.[N].application_account
    string    华为云账号
  page_info
    string    分页信息
  page_info.next_marker
    string    如果存在，则表示可用的输出比当前响应中包含的输出多。在对操作的后续调用中，在标签请求参数中使用此值，以获取输出的下一部分。您应该重复此操作，直到next_marker响应元素返回为null
  page_info.current_count
    integer    本页返回条目数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "applications": [
    {
      "application_account": "8c1eef3a241945f69c3d3a6b0252e783",
      "application_provider_urn": "IdentityCenter:::applicationProvider:custom-saml",
      "application_urn": "IdentityCenter::8c1eef3a241945f69c3d3a6b0xxxxx:application:ins-36218e5b4c2c0504/apl-e7f30081e5ff428c",
      "assignment_config": {
        "assignment_required": true
      },
      "created_date": 1752041671967,
      "description": "ApplicationStartUrl",
      "instance_urn": "IdentityCenter::8c1eef3a241945f69c3d3a6bxxxxx:instance:ins-36218e5b4c2c0504",
      "name": "ApplicationStartUrl",
      "portal_options": {
        "sign_in_options": {
          "application_url": "",
          "origin": "IDENTITY_CENTER"
        },
        "visibility": "ENABLED",
        "visible": true
      },
      "status": "ENABLED"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": null
  }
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
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
