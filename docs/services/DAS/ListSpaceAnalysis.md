# ListSpaceAnalysis

获取空间分析数据列表。实例级别数据来源于文件系统，库级别和表级别数据来源于information_schema.tables表。空间&元数据分析最多分析10000张表，若缺少库表空间数据，可能是因为数据库实例表个数过多或者账号未保存密码。如果为保存密码，请使用用户管理接口或页面录入数据库账号。 支持MySQL、GaussDB(for MySQL)和SQLServer引擎。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/space-analysis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    实例ID
  --datastore_type
    required    string    query    引擎类型
  --object_type
    required    string    query    对象类型
  --database_id
    optional    string    query    数据库ID
  --limit
    optional    string    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --offset
    optional    string    query    偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。offset必须是limit的整数倍。
  --show_instance_info
    optional    string    query    是否返回实例级别数据，取值：true或者false
```

## 请求示例

1. 执行 `hcloud DAS ListSpaceAnalysis --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListSpaceAnalysis --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "database_id": "value",
    "datastore_type": "value",
    "limit": "value",
    "object_type": "value",
    "offset": "value",
    "show_instance_info": "value"
  }
}
```

```bash
hcloud DAS ListSpaceAnalysis --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    记录总数
  db_objects.[N].object_type
    string    对象类型，如果是table，同时需要传database_id
  db_objects.[N].object_name
    string    对象名称
  db_objects.[N].object_id
    string    对象ID
  db_objects.[N].used_size
    integer    已使用空间，以字节为单位
  db_objects.[N].data_size
    integer    数据空间，以字节为单位
  db_objects.[N].index_size
    integer    索引空间，以字节为单位
  db_objects.[N].free_size
    integer    碎片空间，以字节为单位
  db_objects.[N].free_rate
    number    碎片率
  db_objects.[N].estimated_rows
    integer    估算值行数，以字节为单位
  db_objects.[N].db_name
    string    数据库名称
  instance_info.total_size
    integer    实例总空间，以字节为单位。GaussDB(for MySQL)不会返回总空间
  instance_info.used_size
    integer    已使用空间，以字节为单位
  instance_info.data_size
    integer    数据空间，以字节为单位
  instance_info.log_size
    integer    日志空间，以字节为单位
  instance_info.avg_daily_growth
    integer    近七日的数据平均日增长量，以字节为单位
  instance_info.last_result_time
    integer    最后一次分析的结果时间，毫秒单位时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "db_objects": [
    {
      "data_size": 129646592,
      "db_name": "db_01",
      "estimated_rows": 200221,
      "free_rate": 0.2493,
      "free_size": 8388608,
      "index_size": 38895616,
      "object_name": "db_01",
      "object_type": "database",
      "used_size": 171687936
    },
    {
      "data_size": 41484288,
      "db_name": "test_db",
      "estimated_rows": 1101501,
      "free_rate": 0.0325,
      "free_size": 6291456,
      "index_size": 38895616,
      "object_name": "test_db",
      "object_type": "database",
      "used_size": 84574208
    }
  ],
  "instance_info": {
    "data_size": 256262144,
    "last_result_time": 1615323657065,
    "log_size": 2100001252,
    "total_size": 42949672960,
    "used_size": 2635862016
  },
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
