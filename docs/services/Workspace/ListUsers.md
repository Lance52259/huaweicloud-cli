# ListUsers

该接口用于查询桌面用户列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --active_type
    optional    string    query    激活类型，默认为用户激活。
    * USER_ACTIVATE： 用户激活
    * ADMIN_ACTIVATE： 管理员激活
  --description
    optional    string    query    用户描述查询，模糊匹配。
  --disabled
    optional    boolean    query    用户是否被禁用
  --domain
    optional    string    query    域。
  --enterprise_project_id
    optional    string    query    企业项目ID。
  --group_name
    optional    string    query    桌面用户组名，精确匹配。
  --is_query_total_desktops
    optional    boolean    query    是否查询用户绑定的桌面数,true/false,默认true。
  --limit
    optional    string    query    用于分页查询，返回用户数量限制。如果不指定，则返回所有符合条件的用户。
  --offset
    optional    string    query    分页查询起始条数。
  --platform_type
    optional    string    query    用户类型。
    * AD： AD域用户
    * LOCAL： 本地liteAs用户
    * UOS： UOS域用户
  --share_space_desktops
    optional    boolean    query    用户是否已绑定协同桌面,true/false。
  --share_space_subscription
    optional    boolean    query    用户是否已订阅协同，true/false。
  --user_name
    optional    string    query    桌面用户名，长度范围为1-20，不能包含特殊字符，不能以数字开头。
  --user_names
    optional    array<string>    query    桌面用户名列表。
```

## 请求示例

1. 执行 `hcloud Workspace ListUsers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListUsers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "active_type": "value",
    "description": "value",
    "disabled": true,
    "domain": "value",
    "enterprise_project_id": "value",
    "group_name": "value",
    "is_query_total_desktops": true,
    "limit": "value",
    "offset": "value",
    "platform_type": "value",
    "share_space_desktops": true,
    "share_space_subscription": true,
    "user_name": "value",
    "user_names": [
      "value1"
    ]
  }
}
```

```bash
hcloud Workspace ListUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    用户总数。
  users.[N].id
    string    用户ID。
  users.[N].sid
    string    用户ID。
  users.[N].user_name
    string    桌面用户名。
  users.[N].user_email
    string    用户邮箱。
  users.[N].total_desktops
    integer    用户绑定桌面云总数。
  users.[N].user_phone
    string    手机号。
  users.[N].active_type
    string    激活类型，默认为用户激活。
    * USER_ACTIVATE： 用户激活
    * ADMIN_ACTIVATE： 管理员激活
  users.[N].is_pre_user
    boolean    是不是预创建的用户。
  users.[N].account_expires
    string    账户过期时间，0表示永远不过期。
  users.[N].password_never_expired
    boolean    密码是否永不过期，true表示密码永不过期，false表示密码会过期。
  users.[N].account_expired
    boolean    账号是否过期，true表示已过期，false表示未过期。
  users.[N].enable_change_password
    boolean    是否允许修改密码，true表示允许，false表示不允许。
  users.[N].next_login_change_password
    boolean    下次登录是否需要重置密码，true表示需要重置密码，false表示不需要。
  users.[N].description
    string    用户描述。
  users.[N].locked
    boolean    账户是否被锁定，true表示被锁定，false表示未锁定。
  users.[N].disabled
    boolean    账户是否禁用，true表示被禁用，false表示未禁用。
  users.[N].share_space_subscription
    boolean    用户是否订阅协同，true表示已订阅，false表示未订阅。
  users.[N].share_space_desktops
    integer    用户已绑定协同桌面数。
  users.[N].group_names.[N]
    array<string>    加入的组列表。
  users.[N].enterprise_project_id
    string    企业项目ID。
  users.[N].user_info_map
    string    用户信息映射，包含用户的服务等级、操作模式和类型。
  users.[N].domain
    string    域。
  users.[N].certificate_status
    boolean    当前用户是否存在用户证书。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_count": 2,
  "users": [
    {
      "account_expires": "0",
      "disabled": false,
      "enable_change_password": true,
      "id": "8a2c3f9579d240820179d51e6caf0001",
      "locked": false,
      "next_login_change_password": true,
      "total_desktops": 0,
      "user_email": "test@huawei.com",
      "user_name": "api-test"
    },
    {
      "account_expires": "0",
      "disabled": false,
      "enable_change_password": true,
      "id": "8a2c3f9579d240820179d51e6caf0002",
      "locked": false,
      "next_login_change_password": true,
      "total_desktops": 0,
      "user_email": "test@huawei.com",
      "user_name": "api-test2"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
