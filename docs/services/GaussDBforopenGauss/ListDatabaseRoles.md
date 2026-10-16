# ListDatabaseRoles

查询数据库角色列表。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3.1/{{project_id}}/instances/{{instance_id}}/db-role`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --limit
    optional    integer    query    每页显示的条目数量,取值范围[1, 100]，默认10。
  --offset
    optional    integer    query    偏移量表示从此偏移量开始查询, offset大于等于0，默认0。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListDatabaseRoles --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListDatabaseRoles --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GaussDBforopenGauss ListDatabaseRoles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  roles.[N].name
    string    数据库用户/角色名。
  roles.[N].memberof
    string    用户/角色的默认权限。
  roles.[N].lock_status
    boolean    用户/角色是否被锁。
  roles.[N].attribute.rolsuper
    boolean    用户/角色是否具有管理员权限。
  roles.[N].attribute.rolinherit
    boolean    用户/角色是否自动继承其所属角色的权限。
  roles.[N].attribute.rolcreaterole
    boolean    用户/角色是否支持创建其他子用户。
  roles.[N].attribute.rolcreatedb
    boolean    用户/角色是否可以创建数据库。
  roles.[N].attribute.rolcanlogin
    boolean    用户/角色是否可以登录数据库。
  roles.[N].attribute.rolconnlimit
    integer    用户/角色连接实例的最大并发连接数。-1表示没有限制。
  roles.[N].attribute.rolreplication
    boolean    用户/角色是否属于复制角色。
  roles.[N].attribute.rolbypassrls
    boolean    用户/角色是否绕过每个行级安全策略。
  roles.[N].attribute.rolpassworddeadline
    string    用户/角色密码过期时间。
  total_count
    integer    数据库用户/角色总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "roles": [
    {
      "attribute": {
        "rolbypassrls": true,
        "rolcanlogin": true,
        "rolconnlimit": 1000,
        "rolcreatedb": true,
        "rolcreaterole": true,
        "rolinherit": true,
        "rolpassworddeadline": "",
        "rolreplication": true,
        "rolsuper": true
      },
      "lock_status": "root",
      "memberof": "utf8",
      "name": "rds-test"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
