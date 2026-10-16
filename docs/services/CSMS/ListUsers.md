# ListUsers

查询用户列表。

- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`GET /v1/csms/users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    required    integer    query    每页多少条。最小值：10。最大值：100
  --offset
    required    integer    query    第几页。最小值：0
  --org_id
    optional    string    query    组织id，为空时查询所有用户。
  --user_info
    optional    string    query    最长64位，用户名，支持模糊查询
```

## 请求示例

1. 执行 `hcloud CSMS ListUsers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSMS ListUsers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "org_id": "value",
    "user_info": "value"
  }
}
```

```bash
hcloud CSMS ListUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    用户总数。
  users.[N].user_id
    string    用户id。
  users.[N].org_id
    string    用户所属组织。
  users.[N].user_name
    string    用户名。
  users.[N].name
    string    姓名。
  users.[N].mobile
    string    手机号。
  users.[N].email
    string    邮箱。
  users.[N].pwd_must_modify
    boolean    首次登录是否强制修改密码。
  users.[N].pwd_change_at
    string    密码修改时间。
  users.[N].created_at
    string    创建时间。
  users.[N].updated_at
    string    最后一次修改时间。
  users.[N].disabled
    string    是否禁用。
  users.[N].grade
    string    可信等级。
  users.[N].locked
    string    是否锁定。
  users.[N].extension
    string    自定义扩展属性。
  users.[N].user_org_relation_list.[N].org_id
    string    组织id
  users.[N].user_org_relation_list.[N].relation_type
    string    关系类型。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total": 1,
  "users": [
    {
      "created_at": "2022-03-31 16:46:02.964",
      "disabled": false,
      "extension": {},
      "grade": 1,
      "locked": false,
      "mobile": "12345678901",
      "name": "zhangsan",
      "org_id": "20220331135144180-0FA5-EE3B69068",
      "pwd_change_at": "2022-03-31 16:47:51.481",
      "pwd_must_modify": false,
      "updated_at": "2022-03-31 16:48:44.073",
      "user_id": "20220331164602949-904C-D475B60AE",
      "user_name": "zhangsan",
      "user_org_relation_list": [
        {
          "org_id": "20220331135144180-0FA5-EE3B69068",
          "relation_type": "1F"
        },
        {
          "org_id": "20220415103506608-AF59-5CC9081B9",
          "relation_type": 0
        }
      ]
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
