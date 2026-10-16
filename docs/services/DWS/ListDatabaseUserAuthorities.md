# ListDatabaseUserAuthorities

查询用户/角色拥有权限。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/clusters/{{cluster_id}}/db-manager/users/{{name}}/authority`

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
    用户名、角色名。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    分页单页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    1000
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    0
```

## 请求示例

1. 执行 `hcloud DWS ListDatabaseUserAuthorities --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListDatabaseUserAuthorities --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "name": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DWS ListDatabaseUserAuthorities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  authority_list.[N].type
    string    **参数解释**：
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
  authority_list.[N].database
    string    **参数解释**：
    数据库名称。
    **取值范围**：
    不涉及。
  authority_list.[N].schema
    string    **参数解释**：
    模式名称。
    **取值范围**：
    不涉及。
  authority_list.[N].obj_name
    string    **参数解释**：
    对象名称。
    **取值范围**：
    不涉及。
  authority_list.[N].all_object
    boolean    **参数解释**：
    是否所有对象生效。
    **取值范围**：
    不涉及。
  authority_list.[N].future
    boolean    **参数解释**：
    是否对未来对象生效。
    **取值范围**：
    不涉及。
  authority_list.[N].future_object_owners
    string    **参数解释**：
    未来对象-所属用户。
    **取值范围**：
    不涉及。
  authority_list.[N].column_name.[N]
    array<string>    **参数解释**：
    列名。
    **取值范围**：
    不涉及。
  authority_list.[N].privileges.[N].permission
    string    **参数解释**：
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
  authority_list.[N].privileges.[N].grant_with
    boolean    **参数解释**：
    是否包含授权选项。
    **取值范围**：
    不涉及。
  count
    integer    **参数解释**：
    权限总条数。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "authority_list": [
    {
      "all_object": false,
      "column_name": null,
      "database": "gaussdb",
      "future": false,
      "future_object_owners": null,
      "obj_name": null,
      "privileges": [
        {
          "grant_with": false,
          "permission": "CREATE"
        },
        {
          "grant_with": false,
          "permission": "TEMPORARY"
        },
        {
          "grant_with": false,
          "permission": "CONNECT"
        }
      ],
      "schema": null,
      "type": "DATABASE"
    }
  ],
  "count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
