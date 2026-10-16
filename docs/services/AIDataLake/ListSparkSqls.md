# ListSparkSqls

查询工作空间下SparkSql作业列表，此接口为同步接口。支持按作业状态、创建时间、SQL片段等条件进行过滤查询，调用成功后直接返回作业列表数据。可通过[查看SparkSql作业详情](ShowSparkSql.xml)接口查看作业详细信息。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/spark-sqls`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --workspace_id
    required    string    path    **参数解释**：工作空间的ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --create_time_after
    optional    integer    query    **参数解释**：用于查询创建时间在该时间点之后的作业。
    **约束限制**：不涉及。
    **取值范围**：采用unix时间戳格式，单位为毫秒，最小值为1764061598000。
    **默认取值**：不涉及。
  --create_time_before
    optional    integer    query    **参数解释**：用于查询创建时间在该时间点之前的作业。
    **约束限制**：不涉及。
    **取值范围**：采用unix时间戳格式，单位为毫秒，最小值为1764061598000。
    **默认取值**：不涉及。
  --create_user_id
    optional    string    query    **参数解释**：作业创建者ID，用于按创建者过滤作业。
    **约束限制**：不涉及。
    **取值范围**：长度为1~256个字符。
    **默认取值**：不涉及。
  --create_user_name
    optional    string    query    **参数解释**：作业创建者名称，用于按创建者精确过滤作业。
    **约束限制**：不涉及。
    **取值范围**：长度为1~256个字符。
    **默认取值**：不涉及。
  --endpoint_name
    optional    string    query    **参数解释**：端点名称，用于指定查询的SparkSql执行环境。
    **约束限制**：不涉及。
    **取值范围**：只能由英文小写字母、数字及中划线组成，以英文小写字母开头，以英文小写字母或数字结尾，且长度为1~63个字符。
    **默认取值**：不涉及。
  --labels
    optional    string    query    **参数解释**：作业标签，用于按标签过滤作业。格式为“key=value”，其中“=”需要URL编码为“%3D”。
    **约束限制**：不涉及。
    **取值范围**：长度为1~1024个字符。
    **默认取值**：不涉及。
  --limit
    optional    integer    query    **参数解释**：查询记录数，用于指定返回的作业数量。
    **约束限制**：不涉及。
    **取值范围**：1~100。
    **默认取值**：10。
  --marker
    optional    string    query    **参数解释**：作业ID游标位置，用于分页查询。
    **约束限制**：不涉及。
    **取值范围**：采用UUID格式，长度为36个字符。
    **默认取值**：首次查询可不传或传空字符串，后续查询传入上次返回的next_marker值。
  --page_reverse
    optional    boolean    query    **参数解释**：是否反向分页查询。默认为false，表示正向分页查询。
    当设置为true时，表示查询上一页数据，需要配合marker参数使用。
  --statement
    optional    string    query    **参数解释**：SQL片段，用于模糊查询包含指定SQL片段的作业。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128个字符。
    **默认取值**：不涉及。
  --statement_id
    optional    string    query    **参数解释**：SparkSql作业ID，用于查询指定作业。
    **约束限制**：不涉及。
    **取值范围**：只能由英文字母（不区分大小写）、数字、下划线及中划线组成，且长度为1~64个字符。
    **默认取值**：不涉及。
  --statement_types.[N]
    optional    array<string>    query    **参数解释**：作业类型列表，用于按作业类型过滤作业。
    **约束限制**：数组元素数量不能超过4个。
  --states.[N]
    optional    array<string>    query    **参数解释**：SparkSql作业的状态列表，用于按状态过滤作业。
    **约束限制**：数组元素数量不能超过10个。
```

## 请求示例

1. 执行 `hcloud AIDataLake ListSparkSqls --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ListSparkSqls --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "create_time_after": 1,
    "create_time_before": 1,
    "create_user_id": "value",
    "create_user_name": "value",
    "endpoint_name": "value",
    "labels": "value",
    "limit": 1,
    "marker": "value",
    "page_reverse": true,
    "statement": "value",
    "statement_id": "value",
    "statement_types.[N]": [
      "value1"
    ],
    "states.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud AIDataLake ListSparkSqls --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 2,
    "next_marker": "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
  },
  "statements": [
    {
      "catalog_context": {
        "catalog_name": "hive_catalog",
        "database_name": "default"
      },
      "client_token": "019f2601-c9b5-7d94-80f1-b9d3185433fe",
      "create_time": 1698776400000,
      "create_user": {
        "user_id": "user123",
        "user_name": "admin"
      },
      "endpoint_name": "spark-endpoint-01",
      "log_url": "obs://zdf-test/aidatalake/workspace_a1b2c3d4/spark/endpoint_e5f6g7h8/jobs/logs/2026_06_01/sql-engine-6c98db52/spark.log",
      "start_time": 1698776500000,
      "state": "RUNNING",
      "statement": "SELECT * FROM table_name LIMIT 100",
      "statement_id": "6c98db52-cac2-4ff1-9a91-b7793e95557d",
      "statement_type": "DQL"
    },
    {
      "catalog_context": {
        "catalog_name": "hive_catalog",
        "database_name": "db01"
      },
      "client_token": "01928d08-b96b-71fb-95ce-cce0789db8de",
      "create_time": 1782898538890,
      "create_user": {
        "user_id": "user456",
        "user_name": "admin"
      },
      "endpoint_name": "spark-sql-01",
      "log_url": "obs://zdf-test/aidatalake/workspace_a1b2c3d4/spark/endpoint_e5f6g7h8/jobs/logs/2026_06_01/sql-engine-01928d08/spark.log",
      "start_time": 1782898615461,
      "state": "RUNNING",
      "statement": "select * from inventory limit 10",
      "statement_id": "01928d08-b98a-73ce-91df-a7a0dc984207",
      "statement_type": "DQL"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.01011001",
  "error_msg": "Invalid parameter statement",
  "solution_msg": "Please check the input parameters according to the documentation(statement for spark sql)."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
