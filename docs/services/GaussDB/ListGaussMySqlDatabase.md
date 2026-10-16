# ListGaussMySqlDatabase

查询 TaurusDB实例数据库。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/databases`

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
  --charset
    optional    string    query    数据库使用的字符集，如utf8mb4、gbk等。
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --name
    optional    string    query    数据库名称。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud GaussDB ListGaussMySqlDatabase --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ListGaussMySqlDatabase --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "charset": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud GaussDB ListGaussMySqlDatabase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  databases.[N].name
    string    数据库名称。
  databases.[N].charset
    string    数据库使用的字符集，如utf8mb4、gbk等。
  databases.[N].comment
    string    数据库备注。
  databases.[N].users.[N].name
    string    数据库用户名。
  databases.[N].users.[N].host
    string    主机地址。
  databases.[N].users.[N].readonly
    boolean    是否为只读权限：
    - true，表示只读。
    - false，表示可读写。
  total_count
    integer    数据库总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "databases": [
    {
      "charset": "utf8mb4",
      "comment": "database_comment",
      "name": "test",
      "users": [
        {
          "host": "127.0.0.1",
          "name": "gaussdb_mysql_user1",
          "readonly": false
        }
      ]
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
