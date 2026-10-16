# KeystoneListUsersForGroupByAdmin

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)查询用户组中所包含的IAM用户。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3/groups/{{group_id}}/users`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    path    待查询的用户组ID，获取方式请参见：[获取用户组ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
```

## 请求示例

```bash
hcloud IAM KeystoneListUsersForGroupByAdmin/v3 --cli-profile=profileName --group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  links.self
    string    资源链接地址。
  links.previous
    string    前一邻接资源链接地址。
  links.next
    string    后一邻接资源链接地址。
  users.[N].pwd_status
    boolean    IAM用户密码状态。true：需要修改密码，false：不需要修改密码。
  users.[N].domain_id
    string    IAM用户所属账号ID。
  users.[N].last_project_id
    string    IAM用户退出系统前，在控制台最后访问的项目ID。
  users.[N].name
    string    IAM用户名。
  users.[N].description
    string    IAM用户描述信息。
  users.[N].password_expires_at
    string    IAM用户密码过期时间（UTC时间），“null”表示密码不过期。
  users.[N].links.self
    string    资源链接地址。
  users.[N].links.previous
    string    前一邻接资源链接地址。
  users.[N].links.next
    string    后一邻接资源链接地址。
  users.[N].id
    string    IAM用户ID。
  users.[N].enabled
    boolean    IAM用户是否启用。true表示启用，false表示停用，默认为true。
  users.[N].pwd_strength
    string    IAM用户的密码强度。high：密码强度高；mid：密码强度中等；low：密码强度低。
  users.[N].access_mode
    string    IAM用户访问方式。
    - default：默认访问模式，编程访问和管理控制台访问。
    - programmatic：编程访问。
    - console：管理控制台访问。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iam.huaweicloud.com/v3/groups/07609e7eb200250a3f7dc003cb7a4e2d/users"
  },
  "users": [
    {
      "description": "--",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "enabled": true,
      "id": "07609fb9358010e21f7bc003751c7c32",
      "last_project_id": "065a7c66da0010992ff7c0031e5a5e7d",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.huaweicloud.com/v3/users/07609fb9358010e21f7bc003751c7c32"
      },
      "name": "IAMUserA",
      "password_expires_at": null,
      "pwd_status": true
    },
    {
      "description": "",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "enabled": true,
      "id": "076837351e80251c1f0fc003afe43c7e",
      "last_project_id": "065a7c66da0010992ff7c0031e5a5e7d",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.huaweicloud.com/v3/users/076837351e80251c1f0fc003afe43c7e"
      },
      "name": "IAMUserB",
      "password_expires_at": null,
      "pwd_status": true
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
