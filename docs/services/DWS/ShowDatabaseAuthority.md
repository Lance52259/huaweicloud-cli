# ShowDatabaseAuthority

查询数据库对象权限。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/clusters/{{cluster_id}}/db-manager/authority`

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
    required    string    query    **参数解释**：
    数据库名。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --name
    required    array<string>    query    **参数解释**：
    对象名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --type
    required    string    query    **参数解释**：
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
  --schema
    optional    string    query    **参数解释**：
    模式名，对象类型为TABLE、VIEW、COLUMN、FUNCTION、SEQUENCE时必选。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --table
    optional    string    query    **参数解释**：
    表名，对象类型为COLUMN时必选。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS ShowDatabaseAuthority --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ShowDatabaseAuthority --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "database": "value",
    "name": [
      "value1"
    ],
    "schema": "value",
    "table": "value",
    "type": "value"
  }
}
```

```bash
hcloud DWS ShowDatabaseAuthority --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  authorities.[N].name
    string    **参数解释**：
    对象名称。
    **取值范围**：
    不涉及。
  authorities.[N].role_authority.[N].role
    string    **参数解释**：
    角色名称。
    **取值范围**：
    不涉及。
  authorities.[N].role_authority.[N].right_list.[N]
    array<string>    **参数解释**：
    权限列表。
    **取值范围**：
    - SELECT：查找
    - UPDATE：更新。
    - DELETE：删除。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "authorities": [
    {
      "name": "table1",
      "role_authority": [
        {
          "right_list": [
            "SELECT",
            "UPDATE"
          ],
          "role": "role1"
        },
        {
          "right_list": [
            "SELECT",
            "UPDATE"
          ],
          "role": "role2"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
