# CreateDatabaseUser

创建数据库用户/角色。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/clusters/{{cluster_id}}/db-manager/users`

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
    required    string    body    **参数解释**：
    用户名/角色名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --type
    required    string    body    **参数解释**：
    类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    user：数据库用户。
    role：数据库角色。
    **默认取值**：
    不涉及。
  --conn_limit
    optional    integer    body    **参数解释**：
    连接数限制。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --create_db
    optional    boolean    body    **参数解释**：
    是否允许创建数据库。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    false
  --create_role
    optional    boolean    body    **参数解释**：
    是否允许创建角色。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    false
  --desc
    optional    string    body    **参数解释**：
    描述信息。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --grant_list.[N].all_object
    optional    boolean    body    **参数解释**：
    是否所有对象生效。
    **取值范围**：
    不涉及。
  --grant_list.[N].column_name.[N]
    optional    array<string>    body    **参数解释**：
    列名。
    **取值范围**：
    不涉及。
  --grant_list.[N].database
    optional    string    body    **参数解释**：
    数据库名称。
    **取值范围**：
    不涉及。
  --grant_list.[N].future
    optional    boolean    body    **参数解释**：
    是否对未来对象生效。
    **取值范围**：
    不涉及。
  --grant_list.[N].future_object_owners
    optional    string    body    **参数解释**：
    未来对象-所属用户。
    **取值范围**：
    不涉及。
  --grant_list.[N].obj_name
    optional    string    body    **参数解释**：
    对象名称。
    **取值范围**：
    不涉及。
  --grant_list.[N].privileges.[N].grant_with
    optional    boolean    body    **参数解释**：
    是否包含授权选项。
    **取值范围**：
    不涉及。
  --grant_list.[N].privileges.[N].permission
    optional    string    body    **参数解释**：
    权限名称，根据不同数据库对象类型，拥有权限不同。
    **取值范围**：
    - database：CREATE | CONNECT | TEMPORARY | TEMP  ALL  PRIVILEGES
    - schema：CREATE | USAGE | ALTER | DROP  ALL  PRIVILEGES
    - table：SELECT | INSERT | UPDATE | DELETE | TRUNCATE | REFERENCES | TRIGGER | ANALYZE | ANALYSE | VACUUM | ALTER | DROP  ALL  PRIVILEGES
    - view：SELECT | INSERT | UPDATE | DELETE | TRUNCATE | REFERENCES | TRIGGER | ANALYZE | ANALYSE | VACUUM | ALTER | DROP  ALL  PRIVILEGES
    - column：SELECT | INSERT | UPDATE | REFERENCES  ALL  PRIVILEGES
    - function：EXECUTE  ALL  PRIVILEGES
    - sequence：SELECT | UPDATE | USAGE  ALL  PRIVILEGES
    - nodegroup：CREATE | USAGE | COMPUTE  ALL  PRIVILEGES
    - role：role_name（角色名称）
  --grant_list.[N].schema
    optional    string    body    **参数解释**：
    模式名称。
    **取值范围**：
    不涉及。
  --grant_list.[N].type
    optional    string    body    **参数解释**：
    权限类型。
    **取值范围**：
    - DATABASE：数据库。
    - SCHEMA：模式。
    - TABLE：表。
    - VIEW：视图。
    - COLUMN：列。
    - FUNCTION：函数。
    - SEQUENCE：序列。
    - NODEGROUP：节点组。
  --grant_members.[N]
    optional    array<string>    body    **参数解释**：
    授权对象信息。
    **约束限制**：
    不涉及。
    **取值范围**：
    列表项最大值为100。
    **默认取值**：
    不涉及。
  --inherit
    optional    boolean    body    **参数解释**：
    是否允许继承权限。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    false
  --logical_cluster
    optional    string    body    **参数解释**：
    关联的逻辑集群名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --login
    optional    boolean    body    **参数解释**：
    类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    false
  --password
    optional    string    body    **参数解释**：
    密码。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --password_disable
    optional    boolean    body    **参数解释**：
    是否允许密码登录。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：允许密码登录
    - false：不允许密码登录
    
    **默认取值**：
    false
  --system_admin
    optional    boolean    body    **参数解释**：
    是否是系统管理员。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS CreateDatabaseUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS CreateDatabaseUser --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "conn_limit": 1,
    "create_db": true,
    "create_role": true,
    "desc": "value",
    "grant_list": [
      {
        "all_object": true,
        "column_name": [
          {}
        ],
        "database": "value",
        "future": true,
        "future_object_owners": "value",
        "obj_name": "value",
        "privileges": [
          {
            "grant_with": true,
            "permission": "value"
          }
        ],
        "schema": "value",
        "type": "value"
      }
    ],
    "grant_members": [
      {}
    ],
    "inherit": true,
    "logical_cluster": "value",
    "login": true,
    "name": "value",
    "password": "value",
    "password_disable": true,
    "system_admin": true,
    "type": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS CreateDatabaseUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    **参数解释**：
    请求成功时的空白响应。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
