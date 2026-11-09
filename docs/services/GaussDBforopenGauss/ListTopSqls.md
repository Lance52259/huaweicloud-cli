# ListTopSqls

查询TopSQL列表。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/top-sql-list`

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
    不涉及
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --end_time
    required    integer    body    **参数解释**:
    结束时间。
    **约束限制**:
    13位UNIX时间戳格式，单位是毫秒，时区是UTC。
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
    节点ID
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --start_time
    required    integer    body    **参数解释**:
    起始时间。
    **约束限制**:
    13位UNIX时间戳格式，单位是毫秒，时区是UTC。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --db_name
    optional    string    body    **参数解释**:
    Top SQL的数据库名。
    **约束限制**:
    引擎版本8.200及以上显示。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --end_time_utc
    optional    string    body    **参数解释**:
    结束时间。
    **约束限制**:
    UTC时间。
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
  --sql_id
    optional    string    body    **参数解释**:
    Top SQL的归一化SQL ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --sql_text
    optional    string    body    **参数解释**:
    Top SQL的SQL文本，例如 select pg_sleep(5)。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --start_time_utc
    optional    string    body    **参数解释**:
    起始时间。
    **约束限制**:
    UTC时间。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --support_system
    optional    boolean    body    **参数解释**:
    是否支持展示系统用户。
    **约束限制**:
    不涉及。
    **取值范围**:
    - true：支持展示系统用户。
    - false：不支持展示系统用户。
    
    **默认取值**:
    不涉及
  --user_name
    optional    string    body    **参数解释**:
    Top SQL的用户名。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforopenGauss ListTopSqls --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListTopSqls --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "db_name": "postgres",
    "end_time": 1699241325310,
    "end_time_utc": "2025-09-01T01:47:55+0000",
    "instance_id": "4a0d8bce30f84a73adebb1dea294ab9cin14",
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
    "sql_id": "2252773343",
    "sql_text": "select pg_sleep(5)",
    "start_time": 1699195882188,
    "start_time_utc": "2025-09-01T01:47:55+0000",
    "support_system": false,
    "user_name": "rdsAdmin"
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
hcloud GaussDBforopenGauss ListTopSqls --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**:
    Top SQL总条数。
    **取值范围**:
    不涉及。
  top_sql_infos.[N].sql_id
    string    **参数解释**:
    Top SQL的归一化SQL ID。
    **取值范围**:
    不涉及。
  top_sql_infos.[N].user_name
    string    **参数解释**:
    Top SQL的用户名。
    **取值范围**:
    不涉及。
  top_sql_infos.[N].sql_text
    string    **参数解释**:
    Top SQL的SQL文本。
    **取值范围**:
    不涉及。
  top_sql_infos.[N].calls_percent
    string    **参数解释**:
    Top SQL的调用频率占比（%）。
    **取值范围**:
    0-100。
  top_sql_infos.[N].cpu_percent
    string    **参数解释**:
    Top SQL的调用频率占比。
    **取值范围**:
    0-100。
  top_sql_infos.[N].io_percent
    string    **参数解释**:
    Top SQL的IO开销占比。
    **取值范围**:
    0-100。
  top_sql_infos.[N].calls
    string    **参数解释**
    Top SQL的调用次数。
    **取值范围**
    大于等于0。
  top_sql_infos.[N].returned_rows
    string    **参数解释**
    Top SQL的返回元组数。
    **取值范围**
    大于等于0。
  top_sql_infos.[N].tuple_read
    string    **参数解释**
    Top SQL的读取元组数。
    **取值范围**
    大于等于0。
  top_sql_infos.[N].avg_elapse_time
    string    **参数解释**
    Top SQL的平均时间开销。单位ms。
    **取值范围**
    大于等于0。
  top_sql_infos.[N].total_elapse_time
    string    **参数解释**
    Top SQL的总时间开销。单位ms。
    **取值范围**
    大于等于0。
  top_sql_infos.[N].cpu_time
    string    **参数解释**:
    Top SQL的CPU开销。单位ms。
    **取值范围**:
    不涉及。
  top_sql_infos.[N].io_time
    string    **参数解释**:
    Top SQL的IO开销。单位ms。
    **取值范围**:
    不涉及。
  top_sql_infos.[N].min_elapse_time
    string    **参数解释**:
    Top SQL的最小执行时间。单位ms。
    **取值范围**:
    不涉及。
  top_sql_infos.[N].max_elapse_time
    string    **参数解释**:
    Top SQL最大执行时间。单位ms。
    **取值范围**:
    不涉及。
  top_sql_infos.[N].sql_hit_ratio
    string    **参数解释**
    Top SQL的SQL命中率。
    **取值范围**
    大于等于0。
  top_sql_infos.[N].node_id
    string    **参数解释**:
    Top SQL的节点ID。
    **取值范围**:
    不涉及。
  top_sql_infos.[N].db_name
    string    **参数解释**:
    Top SQL的数据库名（引擎版本8.200及以上支持）。
    **取值范围**:
    不涉及。
  top_sql_infos.[N].node_name
    string    **参数解释**:
    Top SQL的节点名称。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "top_sql_infos": [
    {
      "avg_elapse_time": "21799",
      "calls": "1",
      "calls_percent": "0.00",
      "cpu_percent": "0.01",
      "cpu_time": "21869",
      "io_percent": "0.02",
      "io_time": "42",
      "max_elapse_time": "21799",
      "min_elapse_time": "21799",
      "node_id": "0b46316a1c4d44fb8627042c82af6b29no14",
      "node_name": "gauss-3c75-lc_root_0",
      "returned_rows": "0",
      "sql_id": "2252773343",
      "sql_text": "select pg_sleep(5);",
      "total_elapse_time": "21799",
      "tuple_read": "318",
      "user_name": "rdsAdmin"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
