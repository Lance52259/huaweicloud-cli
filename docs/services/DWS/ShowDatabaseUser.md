# ShowDatabaseUser

查询指定用户信息。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/clusters/{{cluster_id}}/db-manager/users/{{name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --name
    required    string    path    **参数解释**：
    用户名/角色名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS ShowDatabaseUser --cli-profile=profileName --project_id=value --cluster_id=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    **参数解释**：
    用户名称。
    **取值范围**：
    不涉及。
  login
    boolean    **参数解释**：
    是否可以登录。
    **取值范围**：
    不涉及。
  createrole
    boolean    **参数解释**：
    创建角色权限。
    **取值范围**：
    不涉及。
  createdb
    boolean    **参数解释**：
    创建数据库权限。
    **取值范围**：
    不涉及。
  systemadmin
    boolean    **参数解释**：
    系统管理员。
    **取值范围**：
    不涉及。
  auditadmin
    boolean    **参数解释**：
    审计管理员。
    **取值范围**：
    不涉及。
  inherit
    boolean    **参数解释**：
    继承所在组权限。
    **取值范围**：
    不涉及。
  useft
    boolean    **参数解释**：
    访问外表权限。
    **取值范围**：
    不涉及。
  conn_limit
    integer    **参数解释**：
    连接数限制。
    **取值范围**：
    不涉及。
  replication
    boolean    **参数解释**：
    是否允许流复制。
    **取值范围**：
    不涉及。
  valid_begin
    integer    **参数解释**：
    角色生效时间。
    **取值范围**：
    不涉及。
  valid_until
    integer    **参数解释**：
    角色过期时间。
    **取值范围**：
    不涉及。
  lock
    boolean    **参数解释**：
    是否锁定。
    **取值范围**：
    不涉及。
  desc
    string    **参数解释**：
    描述。
    **取值范围**：
    不涉及。
  user_type
    string    **参数解释**：
    用户类型。
    **取值范围**：
    - COMMON：公共。
  logical_cluster
    string    **参数解释**：
    description: 所属逻辑集群。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auditadmin": false,
  "conn_limit": -1,
  "createdb": true,
  "createrole": true,
  "desc": "test user",
  "inherit": false,
  "lock": false,
  "logical_cluster": "LC_0221_02",
  "login": true,
  "name": "user1",
  "replication": false,
  "systemadmin": false,
  "useft": true,
  "user_type": "COMMON",
  "valid_begin": 1681971166000,
  "valid_until": 1681971166000
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
