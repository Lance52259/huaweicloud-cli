# ListDatabases

该API用于查询出所有的数据库信息。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/databases`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --keyword
    optional    string    query    过滤关键字
  --limit
    optional    integer    query    查询数量
  --offset
    optional    integer    query    查询偏移量
  --tags
    optional    string    query    标签过滤
  --with-priv
    optional    boolean    query    是否返回隐私信息
```

## 请求示例

1. 执行 `hcloud DLI ListDatabases --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ListDatabases --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "keyword": "value",
    "limit": 1,
    "offset": 1,
    "tags": "value",
    "with-priv": true
  }
}
```

```bash
hcloud DLI ListDatabases --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  database_count
    integer    数据库的总数。
  databases
    array    查询所有数据库的响应参数。
  databases.database_name
    string    数据库名称。
  databases.description
    string    数据库相关的描述信息。
  databases.enterprise_project_id
    string    企业项目ID，“0”表示default，即默认的企业项目。关于如何设置企业项目请参考《企业管理用户指南》。
    说明：
    开通了企业管理服务的用户可设置该参数绑定指定的项目。
  databases.owner
    string    数据库的创建者。
  databases.resource_id
    string    资源ID。
  databases.table_number
    integer    数据库中表的个数。
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "database_count": 1,
  "databases": [
    {
      "database_name": "db1",
      "description": "this is for test",
      "enterprise_project_id": "string",
      "owner": "tenant1",
      "resource_id": "string",
      "table_number": 15
    }
  ],
  "is_success": true,
  "message": "message"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
