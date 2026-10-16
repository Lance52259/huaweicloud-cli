# ShowUserDetail

根据用户id查询用户详情。

- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`GET /v1/csms/users/{{user_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --user_id
    required    string    path    用户id。
```

## 请求示例

```bash
hcloud CSMS ShowUserDetail --cli-profile=profileName --user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  user_id
    string    用户id。
  org_id
    string    用户所属组织。
  user_name
    string    用户名。
  name
    string    姓名。
  mobile
    string    手机号。
  email
    string    邮箱。
  pwd_must_modify
    boolean    首次登录是否强制修改密码。
  pwd_change_at
    string    密码修改时间
  created_at
    string    创建时间。
  updated_at
    string    最后一次修改时间。
  disabled
    boolean    是否禁用。
  grade
    integer    可信等级。
  locked
    string    是否锁定。
  extension
    object    自定义扩展属性。
  user_org_relation_list.[N].org_id
    string    组织id
  user_org_relation_list.[N].relation_type
    string    关系类型。
  domain_id
    string    所属租户ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2022-04-13 16:57:36.532",
  "disabled": false,
  "email": "zhangsan@example.com",
  "extension": {},
  "grade": 1,
  "locked": false,
  "mobile": "12345678901",
  "name": "zhangsan",
  "org_id": "20220117125622909-9346-35755733F",
  "pwd_change_at": "2022-04-14 10:14:01.988",
  "pwd_must_modify": true,
  "updated_at": "2022-04-14 10:14:01.979",
  "user_id": "20220413165737132-3BA0-91FCA2CB7",
  "user_name": "zhangsan",
  "user_org_relation_list": [
    {
      "org_id": "20220117125622909-9346-35755733F",
      "relation_type": 1
    },
    {
      "org_id": "20220415103506608-AF59-5CC9081B9",
      "relation_type": 0
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
