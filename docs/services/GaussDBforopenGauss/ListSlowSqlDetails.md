# ListSlowSqlDetails

根据归一化SQLID，查询该SQL模板详情。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/slow-sql-detail`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --end_time
    required    integer    body    **参数解释**:
    结束日期。
    **约束限制**:
    格式:13位UNIX时间戳格式，单位是毫秒，时区是UTC。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --instance_id
    required    string    body    **参数解释**:
    实例ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --node_ids.[N]
    required    array<string>    body    **参数解释**:
    节点ID数组。
    **约束限制**:
    不涉及。
  --sql_id
    required    string    body    **参数解释**:
    慢SQL的SQL ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --start_time
    required    integer    body    **参数解释**:
    起始日期。
    **约束限制**:
    格式:13位UNIX时间戳格式，单位是毫秒，时区是UTC。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --multi_queries.[N].condition
    optional    string    body    **参数解释**:
    组合条件类型。
    **约束限制**:
    不涉及。
    **取值范围**:
    仅限字符串："AND"、"OR"。
    **默认取值**:
    不涉及。
  --multi_queries.[N].is_fuzzy
    optional    boolean    body    **参数解释**:
    多个过滤检索条件内容集合。
    **约束限制**:
    只支持为true进行模糊查询。
    **取值范围**:
    - true：模糊查询。
    - false：精确匹配。
    
    **默认取值**:
    true
  --multi_queries.[N].name
    optional    string    body    **参数解释**：
    查询字段名称。
    **约束限制**：
    只支持字符串"query"。
    **取值范围**：
    由英文字母（大小写）、数字或下划线组成，长度为 1 至 128 个字符。
    **默认取值**：
    不涉及。
  --multi_queries.[N].values.[N]
    optional    array<string>    body    **参数解释**:
    多个过滤检索条件内容集合。由 1 至 5 个字符串组成的列表。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforopenGauss ListSlowSqlDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListSlowSqlDetails --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_time": "1619452000",
    "instance_id": "this is a demo",
    "multi_queries": [
      {
        "condition": "AND",
        "is_fuzzy": true,
        "name": "query",
        "values": [
          {}
        ]
      }
    ],
    "node_ids": [
      {}
    ],
    "sql_id": 1231241,
    "start_time": "1619452000"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDBforopenGauss ListSlowSqlDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**:
    总条数。
    **取值范围**:
    不涉及。
  slow_sql_details.[N].db_name
    string    **参数解释**:
    数据库名称。
    **取值范围**:
    不涉及。
  slow_sql_details.[N].schema_name
    string    **参数解释**:
    SCHEMA名称。
    **取值范围**:
    不涉及。
  slow_sql_details.[N].sql
    string    **参数解释**:
    变量替换后的完整SQL。当sql_text不返回变量值时，sql返回空字符串。
    **取值范围**:
    不涉及。
  slow_sql_details.[N].sql_id
    string    **参数解释**:
    SQL ID。
    **取值范围**:
    不涉及。
  slow_sql_details.[N].user_name
    string    **参数解释**:
    用户名称。
    **取值范围**:
    不涉及。
  slow_sql_details.[N].client_ip
    string    **参数解释**:
    客户端IP。
    **取值范围**:
    不涉及。
  slow_sql_details.[N].client_port
    string    **参数解释**:
    客户端端口。
    **取值范围**:
    不涉及。
  slow_sql_details.[N].node_id
    string    **参数解释**:
    节点ID。
    **取值范围**:
    不涉及。
  slow_sql_details.[N].node_name
    string    **参数解释**:
    节点名称。
    **取值范围**:
    不涉及。
  slow_sql_details.[N].sql_text
    string    **参数解释**:
    SQL模版。
    **取值范围**:
    不涉及。
  slow_sql_details.[N].query_plan
    string    **参数解释**:
    执行计划。
    **取值范围**:
    不涉及。
  slow_sql_details.[N].start_time
    string    **参数解释**:
    开始时间UTC时间，格式为yyyy-mm-ddThh:mm:ss+0000。
    **取值范围**:
    不涉及。
  slow_sql_details.[N].finish_time
    string    **参数解释**:
    结束时间UTC时间，格式为yyyy-mm-ddThh:mm:ss+0000。
    **取值范围**:
    不涉及。
  slow_sql_details.[N].returned_rows
    integer    **参数解释**:
    返回行。
    **取值范围**:
    不涉及。
  slow_sql_details.[N].fetched_rows
    integer    **参数解释**:
    扫描行。
    **取值范围**:
    不涉及。
  slow_sql_details.[N].fetched_pages
    integer    **参数解释**:
    扫描页。
    **取值范围**:
    不涉及。
  slow_sql_details.[N].hit_pages
    integer    **参数解释**:
    命中页。
    **取值范围**:
    不涉及。
  slow_sql_details.[N].total_time
    string    **参数解释**:
    总耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  slow_sql_details.[N].cpu_time
    string    **参数解释**:
    CPU耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  slow_sql_details.[N].plan_time
    string    **参数解释**:
    计划耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  slow_sql_details.[N].io_time
    string    **参数解释**:
    IO耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  slow_sql_details.[N].lock_count
    integer    **参数解释**:
    加锁次数。
    **取值范围**:
    不涉及。
  slow_sql_details.[N].lock_time
    string    **参数解释**:
    加锁耗时(单位：微秒)。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "slow_sql_details": [
    {
      "client_ip": "192.168.0.1",
      "client_port": "5432",
      "cpu_time": "500000",
      "fetched_pages": 50,
      "fetched_rows": 5000,
      "finish_time": "2024-03-26T11:23:51+0000",
      "hit_pages": 25,
      "io_time": "400000",
      "lock_count": 1,
      "lock_time": "1000",
      "node_id": "88391813e1cb4e93899b210e880fdb1bno20",
      "node_name": "Node1",
      "plan_time": "100000",
      "query_plan": "Seq Scan on large_table ...",
      "returned_rows": 1000,
      "sql_id": "12345",
      "sql_text": "SELECT * FROM large_table WHERE column1 = 'value';",
      "start_time": "2024-03-26T11:23:47+0000",
      "total_time": "1000000",
      "user_name": "john_doe"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
