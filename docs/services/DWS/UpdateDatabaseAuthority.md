# UpdateDatabaseAuthority

修改数据库对象权限。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/clusters/{{cluster_id}}/db-manager/authority`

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
  --database
    required    string    body    **参数解释**：
    数据库名称。
    **取值范围**：
    不涉及。
  --is_grant
    required    boolean    body    **参数解释**：
    是否授权操作。
    **取值范围**：
    不涉及。
  --object_list.[N]
    required    array<string>    body    **参数解释**：
    权限所属对象列表。
    **取值范围**：
    列表项取值[0,2000]。
  --role_list.[N]
    required    array<string>    body    **参数解释**：
    被授权角色列表。
    **取值范围**：
    列表项取值[0,100]。
  --type
    required    string    body    **参数解释**：
    对象类型。
    **取值范围**：
    - DATABASE：数据库。
    - SCHEMA：模式。
    - TABLE：表。
    - VIEW：视图。
    - COLUMN：列。
    - FUNCTION：函数。
    - SEQUENCE：序列。
    - NODEGROUP：节点组。
    - ROLE：角色。
  --all_object
    optional    boolean    body    **参数解释**：
    schema下所有数据库对象权限，默认false。
    **取值范围**：
    不涉及。
  --cascade
    optional    boolean    body    **参数解释**：
    撤销权限是否级联撤销，默认true。
    **取值范围**：
    不涉及。
  --grant_list.[N].grant_with
    optional    boolean    body    **参数解释**：
    是否包含授权选项。
    **取值范围**：
    不涉及。
  --grant_list.[N].permission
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
  --revoke_list.[N].permission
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
  --revoke_list.[N].revoke_with
    optional    boolean    body    **参数解释**：
    是否仅移除授权选项。
    **取值范围**：
    不涉及。
  --schema
    optional    string    body    **参数解释**：
    模式名称。
    **取值范围**：
    不涉及。
  --table
    optional    string    body    **参数解释**：
    表名。
    **取值范围**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS UpdateDatabaseAuthority --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS UpdateDatabaseAuthority --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "all_object": true,
    "cascade": true,
    "database": "value",
    "grant_list": [
      {
        "grant_with": true,
        "permission": "value"
      }
    ],
    "is_grant": true,
    "object_list": [
      {}
    ],
    "revoke_list": [
      {
        "permission": "value",
        "revoke_with": true
      }
    ],
    "role_list": [
      {}
    ],
    "schema": "value",
    "table": "value",
    "type": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS UpdateDatabaseAuthority --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  view_sql.[N]
    array<string>    **参数解释**：
    sql列表。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "view_sql": [
    "GRANT SELECT ON TABLE public.test_t1 TO user1 WITH GRANT OPTION;",
    "GRANT UPDATE ON TABLE public.test_t1 TO user1 ;"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
