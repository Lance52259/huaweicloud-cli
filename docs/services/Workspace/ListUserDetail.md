# ListUserDetail

该接口用于查询指定的桌面用户详情。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/users/{{user_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --user_id
    required    string    path    用户ID。
```

## 请求示例

```bash
hcloud Workspace ListUserDetail --cli-profile=profileName --project_id=value --user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  user_detail.description
    string    用户描述。
  user_detail.id
    string    用户id。
  user_detail.user_name
    string    桌面用户名。
  user_detail.user_email
    string    用户邮箱。
  user_detail.user_phone
    string    手机号。
  user_detail.active_type
    string    激活类型，默认为用户激活。
    * USER_ACTIVATE： 用户激活
    * ADMIN_ACTIVATE： 管理员激活
  user_detail.object_sid
    string    用户sid。
  user_detail.sam_account_name
    string    登录名(windows以前版本)。
  user_detail.user_principal_name
    string    用户登录名。
  user_detail.full_name
    string    全名。
  user_detail.distinguished_name
    string    用户在域树上的唯一位置。
  user_detail.account_type
    integer    账号类型(0：用户；1：用户组)。
  user_detail.when_created
    string    UTC时间毫秒数对应的字符，格式为：yyyy-MM-ddTHH:mm:ss.SSSZ。
  user_detail.account_expires
    integer    账号有效期最后一天对应的UTC时间，以毫秒为单位。
  user_detail.is_pre_user
    boolean    是否是预创建的用户，true表示是预创建用户，false表示不是预创建用户。
  user_detail.user_expired
    boolean    账户是否过期，true表示过期，false表示未过期。
  user_detail.locked
    boolean    账户是否被锁定，true表示被锁定，false表示未锁定。
  user_detail.enable_change_password
    boolean    是否允许修改密码，true表示允许修改密码，false表示不允许。
  user_detail.password_never_expired
    boolean    密码是否永不过期，true表示密码永不过期，false表示密码会过期。
  user_detail.next_login_change_password
    boolean    下次登录是否需要重置密码，true表示需要重置密码，false表示不需要。
  user_detail.disabled
    boolean    账户是否禁用，true表示被禁用，false表示未禁用。
  user_detail.group_names.[N]
    array<string>    加入的组列表。
  user_detail.share_space_subscription
    boolean    用户是否订阅协同，true表示已订阅，false表示未订阅。
  user_detail.share_space_desktops
    integer    用户已绑定协同桌面数。
  user_detail.total_desktops
    integer    用户绑定桌面云总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "user_detail": {
    "account_expires": 0,
    "account_type": 0,
    "description": "api测试用户。",
    "disabled": false,
    "distinguished_name": "api-test",
    "enable_change_password": true,
    "full_name": "api-test",
    "group_names": [
      "DomainUsers"
    ],
    "id": "8a2c3f9579d240820179d51e6caf0001",
    "locked": false,
    "next_login_change_password": true,
    "object_sid": "8a2c3f9579d240820179d51e6caf0001",
    "password_never_expired": false,
    "sam_account_name": "api-test",
    "total_desktops": 0,
    "user_email": "test@huawei.com",
    "user_expired": false,
    "user_name": "api-test",
    "when_created": "2021-06-03T19:43:31.000Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
