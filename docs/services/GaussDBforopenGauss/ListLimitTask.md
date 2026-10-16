# ListLimitTask

根据指定条件查询限流任务列表

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/limit-task-list`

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
  --end_time
    optional    string    query    限流任务结束时间，格式为yyyy-mm-ddThh:mm:ssZ,当前时间指UTC时间。
  --limit
    optional    integer    query    查询记录数。默认为10，不能为负数，最小值为1，最大值为100。
  --limit_type
    optional    string    query    限流类型，支持SQL_ID、SQL_TYPE、SESSION_ACTIVE_MAX_COUNT类型。
  --limit_type_value
    optional    string    query    限流类型值，支持模糊匹配。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
    
    取值范围：0 - 10000
  --rule_name
    optional    string    query    规则名。
  --sql_model
    optional    string    query    sql模板，支持模糊匹配。
  --start_time
    optional    string    query    限流任务开始时间，格式为yyyy-mm-ddThh:mm:ssZ,当前时间指UTC时间。
  --task_name
    optional    string    query    限流任务名，支持模糊匹配。
  --task_scope
    optional    string    query    限流任务范围，目前支持SQL,SESSION。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListLimitTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListLimitTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "limit_type": "value",
    "limit_type_value": "value",
    "offset": 1,
    "rule_name": "value",
    "sql_model": "value",
    "start_time": "value",
    "task_name": "value",
    "task_scope": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ListLimitTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  limit_task_list.[N].task_id
    string    **参数解释**:
    限流任务ID。
    **取值范围**:
    不涉及。
  limit_task_list.[N].task_scope
    string    **参数解释**:
    任务限流范围。
    **取值范围**:
    目前支持SQL，SESSION两种级别范围。
  limit_task_list.[N].limit_type
    string    **参数解释**:
    任务限流类型。
    **取值范围**:
    - 当“task_scope”为SQL时，可选SQL_ID、SQL_TYPE类型。
    - 当“task_scope”为SESSION时，可选SESSION_ACTIVE_MAX_COUNT类型。
  limit_task_list.[N].limit_type_value
    string    **参数解释**:
    任务限流类型值。
    **取值范围**:
    - 当“limit_type”为SQL_ID类型时，该值为选中模板的sql_id。
    - 当“limit_type”为SQL_TYPE类型时，值为SQL类型，为select，update，insert，delete，merge的一种。
    - 当“limit_type”为SESSION_ACTIVE_MAX_COUNT类型时，该值为CPU_OR_MEMORY。
  limit_task_list.[N].task_name
    string    **参数解释**:
    限流任务名。
    **取值范围**:
    不涉及。
  limit_task_list.[N].databases
    string    **参数解释**:
    实例的数据库列表，每个数据库以英文逗号形式隔开。
    **取值范围**:
    不涉及。
  limit_task_list.[N].sql_model
    string    **参数解释**:
    SQL模板，仅当任务类型为SQL_ID时，返回该值。
    **取值范围**:
    不涉及。
  limit_task_list.[N].key_words
    string    **参数解释**:
    关键词，仅当任务类型为SQL_TYPE时，返回该值。
    **取值范围**:
    不涉及。
  limit_task_list.[N].status
    string    **参数解释**:
    限流任务状态。
    **取值范围**:
    当前支持：CREATING，UPDATING，DELETING，WAIT_EXECUTE，EXCUTING，TIME_OVER，DELETED，CREATE_FAILED，UPDATE_FAILED，DELETE_FAILED，EXCEPTION，NODE_SHUT_DOWN。
  limit_task_list.[N].instance_id
    string    **参数解释**:
    实例ID。
    **取值范围**:
    不涉及。
  limit_task_list.[N].rule_name
    string    **参数解释**:
    规则名。
    **取值范围**:
    不涉及。
  limit_task_list.[N].parallel_size
    integer    **参数解释**:
    并发数。
    **取值范围**:
    [0, 2147483647]
  limit_task_list.[N].start_time
    string    **参数解释**:
    限流任务开始时间。
    **取值范围**:
    不涉及。
  limit_task_list.[N].end_time
    string    **参数解释**:
    限流任务结束时间。
    **取值范围**:
    不涉及。
  limit_task_list.[N].cpu_utilization
    integer    **参数解释**:
    CPU利用率阈值，仅当任务类型为SESSION_ACTIVE_MAX_COUNT时，返回该值且只保留整数部分。
    **取值范围**:
    [0, 100)
  limit_task_list.[N].memory_utilization
    integer    **参数解释**:
    内存利用率阈值，仅当任务类型为SESSION_ACTIVE_MAX_COUNT时，返回该值且只保留整数部分。
    **取值范围**:
    [0, 100)
  limit_task_list.[N].created
    string    **参数解释**:
    限流任务创建时间。
    **取值范围**:
    不涉及。
  limit_task_list.[N].updated
    string    **参数解释**:
    限流任务更新时间。
    **取值范围**:
    不涉及。
  limit_task_list.[N].creator
    string    **参数解释**:
    创建者。
    **取值范围**:
    不涉及。
  limit_task_list.[N].modifier
    string    **参数解释**:
    更新者。
    **取值范围**:
    不涉及。
  limit_task_list.[N].node_infos.[N].node_id
    string    **参数解释**:
    节点ID。
    **取值范围**:
    不涉及。
  limit_task_list.[N].node_infos.[N].sql_id
    string    **参数解释**:
    该节点执行的sql语句ID。
    **取值范围**:
    不涉及。
  limit
    integer    查询记录数。
  offset
    integer    索引位置。
  total_count
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "limit": 10,
  "list": [
    {
      "cpu_utilization": null,
      "databases": "test1",
      "end_time": "2023-06-07T01:47:20+0800",
      "instance_id": "7912cd1077b2413fbd6f39a044777537in14",
      "key_words": null,
      "limit_type": "SQL_ID",
      "limit_type_value": "39b6a1a",
      "memory_utilization": null,
      "node_infos": [
        {
          "node_id": "e603348513654c209e4b955d98324655no14",
          "sql_id": "39b6a1a"
        }
      ],
      "parallel_size": 100,
      "rule_name": "dsa48119d86512e0000bin066a1a27",
      "sql_model": "select * from table where id = {id}",
      "start_time": "2023-06-06T01:47:20+0800",
      "status": "creating",
      "task_id": "59b6a1a278844ac48119d86512e0000",
      "task_name": "test1",
      "task_scope": "SQL"
    }
  ],
  "offset": 1,
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
