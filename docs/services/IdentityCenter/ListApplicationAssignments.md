# ListApplicationAssignments

查询应用程序已分配的用户或用户组列表。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`GET /v1/instances/{{instance_id}}/applications/{{application_instance_id}}/assignments`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --application_instance_id
    required    string    path    应用程序实例ID，以app-ins-为前缀
  --instance_id
    required    string    path    IAM Identity Center实例的全局唯一标识符（ID）
  --limit
    optional    integer    query    每个请求返回的最大结果数。
  --marker
    optional    string    query    分页标记
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IdentityCenter ListApplicationAssignments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenter ListApplicationAssignments --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "application_instance_id": "value",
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
hcloud IdentityCenter ListApplicationAssignments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  application_assignments.[N].application_urn
    string    应用程序URN
  application_assignments.[N].principal_id
    string    主体Id
  application_assignments.[N].principal_type
    string    主体类型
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
  "application_assignments": [
    {
      "application_urn": "IdentityCenter::8c1eef3a241945f69c3d3a6bxxxxxx:application:ins-36218e5b4c2xxxx/apl-83142f08178ce349",
      "principal_id": "4b969bc6-e8ed-47ce-b62b-936319xxxx1",
      "principal_type": "USER"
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
