# ListDatabaseUsers

查询所有数据库用户/角色。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/clusters/{{cluster_id}}/db-manager/users`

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
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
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
    1000。
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    0
  --type
    optional    string    query    **参数解释**：
    查询角色还是用户。
    **约束限制**：
    不涉及。
    **取值范围**：
    ROLE：表示查询所有角色。
    USER：表示查询所有用户。
    **默认取值**：
    不涉及。
  --user_type
    optional    string    query    **参数解释**：
    用户类型，COMMON、IAM或者OneAccess。
    **约束限制**：
    不涉及。
    **取值范围**：
    COMMON：表示普通数据库用户。
    IAM：表示IAM同步的数据库用户。
    OneAccess: 表示OneAccess用户。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS ListDatabaseUsers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListDatabaseUsers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "type": "value",
    "user_type": "value"
  }
}
```

```bash
hcloud DWS ListDatabaseUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  users.[N].name
    string    **参数解释**：
    用户名。
    **取值范围**：
    不涉及。
  users.[N].login
    boolean    **参数解释**：
    是否可以登录。
    **取值范围**：
    不涉及。
  users.[N].user_type
    string    **参数解释**：
    用户类型。
    **取值范围**：
    COMMON：表示普通数据库用户。
    IAM：表示IAM同步的数据库用户。
    OneAccess: 表示OneAccess用户。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "users": [
    {
      "login": true,
      "name": "user1",
      "user_type": "COMMON"
    },
    {
      "login": false,
      "name": "user2",
      "user_type": "IAM"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
