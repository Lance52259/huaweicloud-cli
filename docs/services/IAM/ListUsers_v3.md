# ListUsers

该接口可以用于管理员查询用户列表。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3.0/OS-USER/users`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud IAM ListUsers/v3 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  users.[N].areacode
    string    IAM用户手机号的国家码。
  users.[N].create_time
    string    IAM用户创建时间。
  users.[N].description
    string    IAM用户描述信息。
  users.[N].domain_id
    string    IAM用户所属账号ID。
  users.[N].email
    string    IAM用户邮箱。
  users.[N].enabled
    boolean    IAM用户是否启用。true表示启用，false表示停用，默认为true。
  users.[N].id
    string    IAM用户ID。
  users.[N].last_login_time
    string    IAM用户最后登录时间
  users.[N].links.next
    string    后一邻接资源链接地址。
  users.[N].links.previous
    string    前一邻接资源链接地址。
  users.[N].links.self
    string    资源链接地址。
  users.[N].name
    string    IAM用户名。
  users.[N].phone
    string    IAM用户手机号。
  users.[N].pwd_status
    string    IAM用户密码状态。true：需要修改密码，false：不需要修改密码。
  users.[N].pwd_strength
    string    IAM用户密码强度。结果为low/middle/high/none，分别表示密码强度低/中/高/无。
  users.[N].update_time
    string    IAM用户更新时间。
  users.[N].xuser_id
    string    IAM用户在外部系统中的ID。
  users.[N].xuser_type
    string    IAM用户在外部系统中的类型。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "users": [
    {
      "areacode": "",
      "create_time": "2020-08-13 07:45:41.0",
      "description": "",
      "domain_id": "099cbd67ba0033f40f0cc01b826ccae0",
      "email": "",
      "enabled": true,
      "id": "099cbd7e438033f51f03c01b212cf88f",
      "last_login_time": "2020-09-15 19:36:48.0",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.myhuaweicloud.com/v3.0/OS-USER/users/099cbd7e438033f51f03c01b212cf99f"
      },
      "name": "happy003",
      "phone": "-",
      "pwd_status": false,
      "pwd_strength": "high",
      "update_time": null,
      "xuser_id": "",
      "xuser_type": ""
    },
    {
      "areacode": "",
      "create_time": "2020-08-13 07:45:41.0",
      "description": "aaa",
      "domain_id": "099cbd67ba0033f40f0cc01b826ccae0",
      "email": "",
      "enabled": true,
      "id": "099cbd7e438033f51f03c01b212cf99f",
      "last_login_time": "2020-09-15 19:36:48.0",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.myhuaweicloud.com/v3.0/OS-USER/users/099cbd7e438033f51f03c01b212cf99f"
      },
      "name": "happy009",
      "phone": "-",
      "pwd_status": false,
      "pwd_strength": "high",
      "update_time": null,
      "xuser_id": "",
      "xuser_type": ""
    }
  ]
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "IAM.0001",
  "error_msg": "The request you have made requires authentication."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "IAM.0002",
  "error_msg": "You are not authorized to perform the requested action."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "IAM.0004",
  "error_msg": "Could not find %(target)s: %(target_id)s."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "IAM.0006",
  "error_msg": "An unexpected error prevented the server from fulfilling your request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
