# RunSparkSql

执行SparkSql作业，此接口为异步接口。接口调用成功后会返回作业ID（statement_id）,您可以通过查询作业状态接口查询作业执行结果，详情请参见[查询SparkSql作业的状态](ShowSparkSqlState.xml)。


- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/spark-sqls`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Client-Token
    optional    string    header    **参数解释**：服务事务ID，用于链路追踪和问题定位。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --catalog_context
    required    string    body    **参数解释**：Catalog上下文信息，用于指定作业使用的数据目录和数据库。
    **约束限制**：不涉及。
  --catalog_context.catalog_name
    required    string    body    **参数解释**：Catalog名称，用于指定作业使用的数据目录。可在控制台的Catalog管理页面查看，或通过查询Catalog列表接口获取。
    **约束限制**：不涉及。
    **取值范围**：不超过128个字符。
    **默认取值**：不涉及。
  --endpoint_name
    required    string    body    **参数解释**：端点名称，用于指定SparkSql作业运行的计算引擎。可在控制台的端点管理页面查看，或通过查询端点列表接口获取。
    **约束限制**：不涉及。
    **取值范围**：只能以英文小写字母开头，由英文小写字母、数字及中划线组成，以英文小写字母或数字结尾，且长度为1~63个字符。
    **默认取值**：不涉及。
  --statement
    required    string    body    **参数解释**：用户SQL语句，用于执行SparkSql作业。支持DDL、DCL、DQL、DML等多种SQL类型。
    **约束限制**：不涉及。
    **取值范围**：不超过500000个字符。
    **默认取值**：不涉及。
  --catalog_context.database_name
    optional    string    body    **参数解释**：默认数据库名称，用于指定作业默认操作的数据库。如果未指定，则使用Catalog的默认数据库。
    **约束限制**：不涉及。
    **取值范围**：不超过128个字符。
    **默认取值**：不涉及。
  --labels.[N].key
    optional    string    body    **参数解释**：标签的键，用于标识作业的分类维度。例如：env、project等。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128个字符。
    **默认取值**：不涉及。
  --labels.[N].value
    optional    string    body    **参数解释**：标签的值，用于标识作业的具体分类。例如：production、data-analytics等。
    **约束限制**：不涉及。
    **取值范围**：长度为1~512个字符。
    **默认取值**：不涉及。
  --parameters.[N].key
    optional    string    body    **参数解释**：占位符的键，用于在SQL语句中标识参数位置。例如：SQL语句中的${key}。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128个字符。
    **默认取值**：不涉及。
  --parameters.[N].value
    optional    string    body    **参数解释**：占位符的值，用于替换SQL语句中的占位符。根据value_type的不同，值的格式也不同。
    - STRING：字符串，例如：“xxx”。
    - DECIMAL：定点数，例如：“12.1”。
    - INTEGER：整数，例如：“13”。
    - DATE：日期时间戳，例如：“1779188276372”。
    - TIMESTAMP：时间戳，例如：“1779188276372”。
    **取值范围**：长度为1~512个字符。
    **默认取值**：不涉及。
  --parameters.[N].value_type
    optional    string    body    **参数解释**：占位符类型，用于标识占位符值的数据类型。
    **约束限制**：不涉及。
    **取值范围**：
      - STRING：字符串类型。
      - DECIMAL：定点数类型。
      - INTEGER：整型类型。
      - DATE：日期类型。
      - TIMESTAMP：时间类型。
    **默认取值**：STRING。
  --spark_config.{*}
    optional    string    body    **参数解释**：用户自定义Spark参数配置，用于优化作业性能。格式为key/value键值对，Key为参数名称，Value为参数值。例如：spark.executor.memory=4g。
    **约束限制**：参数配置项数量不能超过100条，每个参数值的长度不超过1024个字符。
  --timeout
    optional    string    body    **参数解释**：作业超时配置，用于设置作业排队和运行的超时时间。
    **约束限制**：不涉及。
  --timeout.queued_timeout
    optional    integer    body    **参数解释**：作业排队超时时间，单位为分钟。如果超过此时间作业仍未开始运行，则作业会被标记为排队超时并失败。
    **取值范围**：10~180分钟。
  --timeout.running_timeout
    optional    integer    body    **参数解释**：作业运行超时时间，单位为分钟。如果超过此时间作业仍未运行结束，则作业会被取消并标记为运行超时。
    **取值范围**：10~720分钟。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake RunSparkSql --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake RunSparkSql --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "catalog_context": {
      "catalog_name": "string",
      "database_name": "string"
    },
    "endpoint_name": "string",
    "labels": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "parameters": [
      {
        "key": "string",
        "value": "string",
        "value_type": "STRING"
      }
    ],
    "spark_config": {
      "{*}": "value"
    },
    "statement": "string",
    "timeout": {
      "queued_timeout": 0,
      "running_timeout": 0
    }
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake RunSparkSql --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  statement_id
    string    **参数解释**：作业ID，用于唯一标识本次执行的SparkSql作业。可通过此ID查询作业状态和执行结果。
    **取值范围**：采用UUID格式，长度为36个字符，例如：6c98db52-cac2-4ff1-9a91-b7793e95557d。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "statement_id": "6c98db52-cac2-4ff1-9a91-b7793e95557d"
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
