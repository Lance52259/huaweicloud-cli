# ListGaussMySqlDatabaseUser

查询云数据库 TaurusDB实例数据库用户。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/db-users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID。
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud GaussDB ListGaussMySqlDatabaseUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ListGaussMySqlDatabaseUser --skeleton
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
hcloud GaussDB ListGaussMySqlDatabaseUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  users.[N].name
    string    数据库用户名。
  users.[N].host
    string    主机地址。
  users.[N].comment
    string    数据库用户备注。
  users.[N].databases.[N].name
    string    数据库名称。
  users.[N].databases.[N].readonly
    boolean    是否为只读权限：
    - true，表示只读。
    - false，表示可读写。
  total_count
    integer    实例的数据库用户总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_count": 1,
  "users": [
    {
      "comment": "database_user_comment",
      "databases": [
        {
          "name": "test",
          "readonly": false
        }
      ],
      "host": "127.0.0.1",
      "name": "gaussdb_mysql_user1"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
