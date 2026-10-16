# ListDatabases

获取数据库列表

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/{{connection_id}}/databases`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    数据所在空间的id值
  --connection_id
    required    string    path    数据连接id
  --limit
    optional    string    query    数据条数限制
  --offset
    optional    string    query    偏移量
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListDatabases --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListDatabases --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "connection_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListDatabases --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    当前数据连接数据库记录数
  dw_id
    string    数据连接id
  databases.[N].database_name
    string    数据库名称
  databases.[N].description
    string    数据库描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "databases": [
    {
      "database_name": "dlcatalog_2fe5",
      "description": null
    },
    {
      "database_name": "dlcatalog_3e24",
      "description": null
    },
    {
      "database_name": "dlcatalog_677a",
      "description": null
    },
    {
      "database_name": "dlcatalog_86e4",
      "description": null
    },
    {
      "database_name": "dlcatalog_ced5",
      "description": null
    }
  ],
  "dw_id": "f6ce0c0de8f14ba8b7fbf23486b8ec16",
  "total_count": 21
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
