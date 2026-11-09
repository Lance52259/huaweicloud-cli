# ListPermissionSets

查询指定实例下的权限集列表。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`GET /v1/instances/{{instance_id}}/permission-sets`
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
  --name
    optional    string    query    权限集名称。
  --permission_set_id
    optional    string    query    权限集的全局唯一标识符（ID）。
  --permission_urn
    optional    string    query    权限集的全局唯一URN。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IdentityCenter ListPermissionSets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenter ListPermissionSets --skeleton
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
    "marker": "value",
    "name": "value",
    "permission_set_id": "value",
    "permission_urn": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IdentityCenter ListPermissionSets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  permission_sets.[N].created_date
    integer    权限集的创建时间
  permission_sets.[N].description
    string    权限集的描述
  permission_sets.[N].name
    string    权限集的名称
  permission_sets.[N].permission_set_id
    string    权限集的唯一标识
  permission_sets.[N].relay_state
    string    用于在联合身份验证过程中重定向应用程序中的用户
  permission_sets.[N].session_duration
    string    应用程序用户会话在ISO-8601标准中有效的时间长度
  permission_sets.[N].permission_urn
    string    权限集的统一资源名称（URN）
  page_info
    string    包含分页信息的对象
  page_info.next_marker
    string    如果存在，则表示可用的输出比当前响应中包含的输出多。在对操作的后续调用中，在标签请求参数中使用此值，以获取输出的下一部分。您应该重复此操作，直到next_marker响应元素返回为null
  page_info.current_count
    integer    本页返回条目数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": null
  },
  "permission_sets": [
    {
      "created_date": 1754290229613,
      "description": "",
      "name": "admin",
      "permission_set_id": "ps-15d767962xxxxx",
      "permission_urn": "IdentityCenter::9ec6f4f5dd28485cxxxxx:permissionSet:ins-def093a6dd69fa62/ps-15d76796xxxxxx",
      "relay_state": "",
      "session_duration": "PT1H"
    }
  ]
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
