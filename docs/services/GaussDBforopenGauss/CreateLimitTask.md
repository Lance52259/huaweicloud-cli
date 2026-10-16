# CreateLimitTask

根据具体范围和类型，进行限流任务的创建

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/limit-task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --limit_type
    required    string    body    限流类型：当限流范围为SQL级别时，可选SQL_ID、SQL_TYPE类型，当限流范围为SESSION级别时，可选SESSION_ACTIVE_MAX_COUNT类型。
  --limit_type_value
    required    string    body    限流类型，当限流类型为SQL_ID类型时，该值为选中模板的sqlId，当限流类型为SQL_TYPE类型时，值为SQL类型，目前支持select，update，insert，delete，meger五种值，当限流类型为SESSION_ACTIVE_MAX_COUNT类型时，只支持CPU_OR_MEMORY一种值。
  --parallel_size
    required    integer    body    并发数，大于等于零的正整数，取值范围[0, 2147483647]。
  --task_name
    required    string    body    限流任务名，必传，只能为英文字母大小写，下划线，数字和$符，最大长度为100个字符。
  --task_scope
    required    string    body    限流任务范围，目前支持SQL,SESSION级别范围。
  --cpu_utilization
    optional    integer    body    cpu利用率阈值，正整数，取值范围[0,100）,如果类型为SESSION_ACTIVE_MAX_COUNT，必传，不支持和内存利用率阈值同时为0，如果选择只限制CPU、内存中的其中一个，则另一个必须传值0。
  --databases
    optional    string    body    CN节点数据库组,每个数据库字符串以逗号形式隔,如果类型为SQL_TYPE，则为必传。
  --end_time
    optional    string    body    任务结束时间,取值范围：非空且大于任务开始时间，格式必须为yyyy-mm-ddThh:mm:ssZ,当前时间指UTC时间，SQL范围必传。
  --key_words
    optional    string    body    关键词，当且仅当类型为SQL_TYPE，必传，多个关键词以逗号隔开，数量范围为[2，100]个，每个关键词长度范围[2，64]位，关键词不允许包含 " 或 \ 或 {} 或 null值 以及非首尾的空格符。
  --memory_utilization
    optional    integer    body    内存利用率阈值，正整数，取值范围[0,100）,如果类型为SESSION_ACTIVE_MAX_COUNT，必传，不支持和cpu利用率阈值同时为0，如果选择只限制CPU、内存中的其中一个，则另一个必须传值0。
  --node_infos.[N].node_id
    optional    string    body    **参数解释**:
    节点ID。
    **约束限制**:
    必须是当前实例的某一个节点ID。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --node_infos.[N].sql_id
    optional    string    body    **参数解释**:
    该节点执行的SQL语句ID。
    **约束限制**:
    如果“limit_type”为SQL_ID，必须与“limit_type_value”值一致。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --sql_model
    optional    string    body    CN节点执行过的SQL模板,如果类型为SQLID，则为必传。
  --start_time
    optional    string    body    任务开始时间,取值范围：非空且大于等于当前时间的前俩分钟，格式必须为yyyy-mm-ddThh:mm:ssZ,当前时间指UTC时间，SQL范围必传。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss CreateLimitTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss CreateLimitTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cpu_utilization": 1,
    "databases": "value",
    "end_time": "value",
    "key_words": "value",
    "limit_type": "value",
    "limit_type_value": "value",
    "memory_utilization": 1,
    "node_infos": [
      {
        "node_id": "value",
        "sql_id": "value"
      }
    ],
    "parallel_size": 1,
    "sql_model": "value",
    "start_time": "value",
    "task_name": "value",
    "task_scope": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss CreateLimitTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    限流任务ID。
  task_scope
    string    任务限流范围，与请求参数相同。
  limit_type
    string    任务限流类型，与请求参数相同。
  limit_type_value
    string    任务限流类型值，与请求参数相同。
  databases
    string    CN节点数据库组，每个数据库字符串以逗号形式隔开。
  task_name
    string    限流任务名。
  sql_model
    string    SQL模板,仅当任务类型为SQL_ID时，返回该值且与请求参数相同。
  key_words
    string    关键词，仅当任务类型为SQL_TYPE时，返回该值且与请求参数相同。
  status
    string    限流任务状态，当前支持：CREATING，UPDATEING，DELETING，WAIT_EXCUTE，EXCUTING，TIME_OVER，DELETED，CREATE_FAILED，UPDATE_FAILED，DELETE_FAILED，EXCEPTION，NODE_SHUT_DOWN。
  instance_id
    string    **参数解释**:
    实例ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  rule_name
    string    规则名。
  parallel_size
    integer    并发数，与请求参数相同。
  cpu_utilization
    integer    cpu利用率阈值，仅当任务类型为SESSION_ACTIVE_MAX_COUNT时，返回该值且只保留正整数。
  memory_utilization
    integer    内存利用率阈值，仅当任务类型为SESSION_ACTIVE_MAX_COUNT时，返回该值且只保留正整数。
  start_time
    string    限流任务开始时间，与请求参数相同，格式为yyyy-mm-ddThh:mm:ssZ，当前时间指UTC时间。
  end_time
    string    限流任务结束时间，与请求参数相同，格式为yyyy-mm-ddThh:mm:ssZ，当前时间指UTC时间。
  created
    string    创建时间为本地时间，格式为yyyy-mm-ddThh:mm:ssZ。
  updated
    string    更新时间为本地时间，格式为yyyy-mm-ddThh:mm:ssZ。
  creator
    string    创建者。
  modifier
    string    更新者。
  node_infos.[N].node_id
    string    节点id。
  node_infos.[N].sql_id
    string    该节点执行的sql语句id。
  job_id
    string    工作流ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created": "2023-06-06T01:47:20+0800",
  "creator": "dbs_01",
  "databases": "test1",
  "end_time": "2023-06-07T01:47:20+0800",
  "key_words": "test",
  "limit_type": "SQL_TYPE",
  "limit_type_value": "select",
  "parallel_size": 100,
  "rule_name": "dsa48119d86512e0000bin066a1a27",
  "start_time": "2023-06-06T01:47:20+0800",
  "status": "creating",
  "task_id": "59b6a1a278844ac48119d86512e0000",
  "task_name": "test1",
  "updated": "2023-06-06T01:47:20+0800"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
