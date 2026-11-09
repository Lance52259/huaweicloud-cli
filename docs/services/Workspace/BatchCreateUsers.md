# BatchCreateUsers

该接口用于批量创建用户。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/users/batch-create`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --users.[N].user_name
    required    string    body    用户名称。
  --users.[N].account_expires
    optional    string    body    账户过期时间，0表示永远不过期。时间格式：yyyy-MM-ddTHH:mm:ssZ或yyyy-MM-ddTHH:mm:ss.SSSZ。
  --users.[N].active_type
    optional    string    body    激活类型，默认为用户激活。
    * USER_ACTIVATE： 用户激活。创建后，用户自行激活。需填写用户名、邮箱或手机号，创建后将发送用户登录信息（接入地址、企业ID、用户名、密码）至邮箱或手机号短信。
    * ADMIN_ACTIVATE： 管理员激活。对接AD域场景，只需要配置用户名，用户名与AD服务器上已创建的用户名保持一致；未对接AD域场景，需填写用户名、密码，请妥善保管您为用户设置的密码。
  --users.[N].alias_name
    optional    string    body    别名。
  --users.[N].description
    optional    string    body    用户描述，字符串长度区间[0, 255]。
  --users.[N].domain
    optional    string    body    用户所属域，domain为空时，默认主域。
  --users.[N].enable_change_password
    optional    boolean    body    是否允许用户更改密码，缺省值为true。
  --users.[N].enterprise_project_id
    optional    string    body    企业项目ID。
  --users.[N].group_ids.[N]
    optional    array<string>    body    用户组的专有ID列表。
  --users.[N].next_login_change_password
    optional    boolean    body    下次登录是否必须更改密码，缺省值为true。该字段只在active_type为ADMIN_ACTIVATE时生效。
  --users.[N].password
    optional    string    body    用户初始密码。管理员激活模式需要输入。
  --users.[N].user_email
    optional    string    body    用户邮箱。
  --users.[N].user_info_map
    optional    string    body    用户信息映射，包含用户的服务等级、操作模式和类型。
  --users.[N].user_phone
    optional    string    body    用户手机号。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace BatchCreateUsers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace BatchCreateUsers --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "users": [
      {
        "account_expires": "string",
        "active_type": "ADMIN_ACTIVATE",
        "alias_name": "string",
        "description": "string",
        "domain": "string",
        "enable_change_password": true,
        "enterprise_project_id": "string",
        "group_ids": [
          {}
        ],
        "next_login_change_password": true,
        "password": "string",
        "user_email": "string",
        "user_info_map": "string",
        "user_name": "string",
        "user_phone": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace BatchCreateUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
