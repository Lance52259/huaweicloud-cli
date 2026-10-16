# ShowUser

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)查询IAM用户详情，或IAM用户查询自己的详情。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3.0/OS-USER/users/{{user_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --user_id
    required    string    path    待查询的IAM用户ID，获取方式请参见：[获取账号、IAM用户、项目、用户组、委托的名称和ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
```

## 请求示例

```bash
hcloud IAM ShowUser/v3 --cli-profile=profileName --user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  user.enabled
    boolean    IAM用户是否启用。true表示启用，false表示停用，默认为true。
  user.id
    string    IAM用户ID。
  user.domain_id
    string    IAM用户所属账号ID。
  user.name
    string    IAM用户名。
  user.links.self
    string    资源链接地址。
  user.links.previous
    string    前一邻接资源链接地址。
  user.links.next
    string    后一邻接资源链接地址。
  user.xuser_id
    string    IAM用户在外部系统中的ID。
  user.xuser_type
    string    IAM用户在外部系统中的类型。
  user.areacode
    string    IAM用户手机号的国家码。
  user.email
    string    IAM用户邮箱。
  user.phone
    string    IAM用户手机号。
  user.pwd_status
    boolean    IAM用户密码状态。true：需要修改密码，false：不需要修改密码。
  user.update_time
    string    IAM用户更新时间。
  user.create_time
    string    IAM用户创建时间。
  user.last_login_time
    string    IAM用户最后登录时间。
  user.last_pwd_auth_time
    string    IAM用户最后使用密码认证时间。
  user.pwd_strength
    string    IAM用户密码强度。结果为Low/Middle/High/None，分别表示密码强度低/中/高/无。
  user.is_domain_owner
    boolean    IAM用户是否为根用户。
  user.access_mode
    string    IAM用户访问模式。
  user.description
    string    IAM用户描述信息
  user.pwd_create_time
    string    IAM用户密码创建更新时间。
  user.modify_pwd_time
    string    IAM用户更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "user": {
    "access_mode": "default",
    "areacode": "",
    "create_time": "2020-07-08 02:19:03.0",
    "description": "aaa",
    "domain_id": "086ba757f90089cf0fe5c000dbe7f4e0",
    "email": "",
    "enabled": true,
    "id": "093f75808b8089ba1f6dc000c7cac021",
    "is_domain_owner": false,
    "last_login_time": null,
    "last_pwd_auth_time": null,
    "links": {
      "next": null,
      "previous": null,
      "self": "https://iam.huaweicloud.com/v3.0/OS-USER/users/093f75808b8089ba1f6dc000c7cac021"
    },
    "name": "autotest1",
    "phone": "-",
    "pwd_status": false,
    "pwd_strength": "Strong",
    "update_time": null,
    "xuser_id": "",
    "xuser_type": ""
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
