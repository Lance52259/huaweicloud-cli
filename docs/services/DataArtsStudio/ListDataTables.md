# ListDataTables

获取数据源中的表

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/{{connection_id}}/datatables`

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
  --database_name
    required    string    query    数据库名称
  --limit
    optional    string    query    数据条数限制
  --offset
    optional    string    query    偏移量
  --table_name
    optional    string    query    指定查询表的名称
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListDataTables --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListDataTables --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "connection_id": "value",
    "project_id": "value"
  },
  "query": {
    "database_name": "value",
    "limit": "value",
    "offset": "value",
    "table_name": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListDataTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    当前数据库中表的记录数
  tables.[N].table_name
    string    表名称
  tables.[N].table_id
    string    表id
  tables.[N].table_name_cn
    string    表的中文名称
  tables.[N].columns
    string    表中字段
  tables.[N].dw_id
    string    数据连接id
  tables.[N].dw_name
    string    数据连接名称
  tables.[N].dw_type
    string    数据连接类型
  tables.[N].database_name
    string    数据库名称
  tables.[N].schema_name
    string    schema名称
  tables.[N].life_cycle
    integer    表的生命周期
  tables.[N].description
    string    表的描述
  tables.[N].user_id
    string    用户id
  tables.[N].user_name
    string    用户名称
  tables.[N].project_id
    string    数据连接id
  tables.[N].create_time
    string    表的创建时间
  tables.[N].table_size
    integer    表的大小
  tables.[N].total_count
    integer    当前查询条件下表的总记录数
  tables.[N].is_valid
    integer    表是否合规
  tables.[N].extra_setting
    string    表的额外设置
  tables.[N].partitioned
    boolean    是否进行数据分区
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tables": [
    {
      "columns": null,
      "create_time": null,
      "database_name": "postgres",
      "description": null,
      "dw_id": "9b18c0ad6ef5404caef4e6cbaccdae6f",
      "dw_name": "dws_xiaoyu",
      "dw_type": "DWS",
      "extra_setting": null,
      "is_valid": 1,
      "life_cycle": 0,
      "partitioned": true,
      "project_id": null,
      "schema_name": "dm_autotest",
      "table_id": "NativeTable-9b18c0ad6ef5404caef4e6cbaccdae6f-postgres-dm_autotest-kuaallfuhe01",
      "table_name": "kuaallfuhe01",
      "table_name_cn": null,
      "table_size": 0,
      "total_count": 15,
      "user_id": "ei_dayu_y00321344_01",
      "user_name": null
    }
  ],
  "total_count": 15
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
