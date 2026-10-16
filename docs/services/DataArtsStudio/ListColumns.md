# ListColumns

获取数据源中表的字段

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/{{connection_id}}/datatables/{{table_id}}/columns`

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
  --table_id
    required    string    path    表id
  --limit
    optional    string    query    数据条数限制
  --offset
    optional    string    query    偏移量
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListColumns --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListColumns --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "connection_id": "value",
    "project_id": "value",
    "table_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListColumns --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  table_id
    string    表id
  total_count
    integer    当前表中字段记录数
  columns.[N].comment
    string    字段注解
  columns.[N].column_name
    string    字段名称
  columns.[N].column_type
    string    字段类型
  columns.[N].seq_number
    integer    字段的顺序
  columns.[N].primary
    boolean    字段是否为主键
  columns.[N].partition_col
    boolean    是否对字段进行分割
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "columns": [
    {
      "column_name": "age",
      "column_type": "integer",
      "comment": "",
      "partition_col": false,
      "primary": false,
      "seq_number": 2
    },
    {
      "column_name": "address",
      "column_type": "character varying",
      "comment": "",
      "partition_col": false,
      "primary": false,
      "seq_number": 3
    },
    {
      "column_name": "phonenum",
      "column_type": "character varying",
      "comment": "",
      "partition_col": false,
      "primary": false,
      "seq_number": 4
    }
  ],
  "table_id": "NativeTable-9b18c0ad6ef5404caef4e6cbaccdae6f-postgres-dm_autotest-QQQQQQQstudents_infoweq",
  "total_count": 7
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
