# ListSqlLimitTask

根据指定条件查询SQL限流任务列表。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3.1/{{project_id}}/instances/{{instance_id}}/limit-task-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
    只能由英文字母、数字组成，且长度为32个字符。
    **默认取值**:
    不涉及。
  --limit
    required    integer    body    **参数解释**:
    查询记录数。
    **约束限制**:
    不涉及。
    **取值范围**:
    不能为负数，最小值为1，最大值为100。
    **默认取值**:
    10
  --offset
    required    integer    body    **参数解释**:
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。
    **约束限制**:
    不涉及。
    **取值范围**:
    0 - 10000
    **默认取值**:
    0（偏移0条数据，表示从第一条数据开始查询）。
  --limit_type
    optional    string    body    **参数解释**:
    限流类型。
    **约束限制**:
    不涉及。
    **取值范围**:
    支持SQL_ID、SQL_TYPE、SESSION_ACTIVE_MAX_COUNT类型。
    **默认取值**:
    不涉及。
  --limit_type_value
    optional    string    body    **参数解释**:
    限流类型值，支持模糊匹配。
    **约束限制**:
    不涉及。
    **取值范围**:
    长度为1~19字符，且只能包含大小写字母、数字和_。
    **默认取值**:
    不涉及。
  --node_ids.[N]
    optional    array<string>    body    **参数解释**:
    限流任务NodeID列表。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --rule_name
    optional    string    body    **参数解释**:
    规则名。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --sql_id
    optional    string    body    **参数解释**:
    限流任务SQL_ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    1 到 19 位的正整数（首位不为 0）。
    **默认取值**:
    不涉及。
  --task_name
    optional    string    body    **参数解释**:
    限流任务名，支持模糊匹配。
    **约束限制**:
    不涉及。
    **取值范围**:
    长度为1~100字符，只能包含大小写字母、数字、-、_和$。
    **默认取值**:
    不涉及。
  --task_scope
    optional    string    body    **参数解释**:
    限流任务范围。
    **约束限制**:
    不涉及。
    **取值范围**:
    目前支持SQL、SESSION。
    **默认取值**:
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListSqlLimitTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListSqlLimitTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "limit": 1,
    "limit_type": "value",
    "limit_type_value": "value",
    "node_ids": [
      {}
    ],
    "offset": 1,
    "rule_name": "value",
    "sql_id": "value",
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
hcloud GaussDBforopenGauss ListSqlLimitTask --cli-profile=profileName --cli-jsonInput=request.json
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
    不涉及。
  limit_task_list.[N].limit_type
    string    **参数解释**:
    任务限流类型。
    **取值范围**:
    不涉及。
  limit_task_list.[N].limit_type_value
    string    **参数解释**:
    任务限流类型值。
    **取值范围**:
    不涉及。
  limit_task_list.[N].task_name
    string    **参数解释**:
    限流任务名。
    **取值范围**:
    不涉及。
  limit_task_list.[N].databases
    string    **参数解释**:
    CN节点数据库组。
    **取值范围**:
    每个数据库字符串以逗号形式隔开。
  limit_task_list.[N].key_words
    string    **参数解释**:
    关键词。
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
    不涉及。
  limit_task_list.[N].start_time
    string    **参数解释**:
    限流任务开始时间。
    **取值范围**:
    格式为yyyy-mm-ddThh:mm:ssZ，当前时间指UTC时间。
  limit_task_list.[N].end_time
    string    **参数解释**:
    限流任务结束时间。
    **取值范围**:
    格式为yyyy-mm-ddThh:mm:ssZ，当前时间指UTC时间。
  limit_task_list.[N].cpu_utilization
    integer    **参数解释**:
    CPU利用率。
    **取值范围**:
    不涉及。
  limit_task_list.[N].memory_utilization
    integer    **参数解释**:
    内存利用率。
    **取值范围**:
    不涉及。
  limit
    integer    **参数解释**:
    查询记录数。
    **取值范围**:
    不涉及。
  offset
    integer    **参数解释**:
    索引位置。
    **取值范围**:
    不涉及。
  total_count
    integer    **参数解释**:
    总数。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "limit": 10,
  "limit_task_list": [
    {
      "cpu_utilization": null,
      "databases": "test1",
      "end_time": "2023-12-30T02:00:00Z",
      "instance_id": "39b6a1a278844ac48119d86512e0000bin06",
      "key_words": null,
      "limit_type": "SQL_ID",
      "memory_utilization": null,
      "parallel_size": 100,
      "rule_name": "dsa48119d86512e0000bin066a1a27",
      "start_time": "2023-12-30T02:00:00Z",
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
