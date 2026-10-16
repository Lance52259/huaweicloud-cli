# ListDatabaseUserRoles

查询用户所属角色。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/clusters/{{cluster_id}}/db-manager/users/{{name}}/roles`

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
  --limit
    optional    string    query    **参数解释**：
    分页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    1000
  --offset
    optional    string    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    0
  --query_all
    optional    string    query    **参数解释**：
    是否查询所有角色，包含系统角色。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS ListDatabaseUserRoles --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListDatabaseUserRoles --skeleton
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
    "limit": "value",
    "offset": "value",
    "query_all": "value"
  }
}
```

```bash
hcloud DWS ListDatabaseUserRoles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  roles.[N].name
    string    **参数解释**：
    角色名。
    **取值范围**：
    不涉及。
  roles.[N].desc
    string    **参数解释**：
    角色描述。
    **取值范围**：
    不涉及。
  roles.[N].permission
    boolean    **参数解释**：
    是否允许授予某个角色特定的权限。
    **取值范围**：
    不涉及。
  roles.[N].grant_with
    boolean    **参数解释**：
    是否允许该角色将已获得的权限再转授给其他角色。
    **取值范围**：
    不涉及。
  count
    integer    **参数解释**：
    总条数。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 6,
  "roles": [
    {
      "desc": "",
      "grant_with": false,
      "name": "gs_role_analyze_any",
      "permission": false
    },
    {
      "desc": "",
      "grant_with": false,
      "name": "gs_role_read_all_stats",
      "permission": false
    },
    {
      "desc": "",
      "grant_with": false,
      "name": "gs_role_signal_backend",
      "permission": false
    },
    {
      "desc": "",
      "grant_with": false,
      "name": "gs_role_vacuum_any",
      "permission": false
    },
    {
      "desc": "",
      "grant_with": false,
      "name": "s_7fdc8198",
      "permission": false
    },
    {
      "desc": "",
      "grant_with": false,
      "name": "s_b31e8979",
      "permission": false
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
