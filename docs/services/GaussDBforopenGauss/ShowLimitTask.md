# ShowLimitTask

查询限流任务详情

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/limit-task/{{task_id}}`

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
  --task_id
    required    string    path    限流任务id。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ShowLimitTask --cli-profile=profileName --project_id=value --instance_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_name
    string    限流任务名传。
  limit_type
    string    任务限流类型。
  parallel_size
    integer    并发数。
  start_time
    string    限流任务开始时间,格式为yyyy-mm-ddThh:mm:ssZ，当前时间指UTC时间。
  end_time
    string    限流任务结束时间,格式为yyyy-mm-ddThh:mm:ssZ，当前时间指UTC时间。
  task_running_time
    integer    限流任务已执行时间，单位秒。
  limit_count
    integer    限流任务拦截次数。
  rule_name
    string    规则名。
  memory_utilization
    integer    内存利用率，仅当任务类型为SESSION_ACTIVE_MAX_COUNT时，返回该值且与请求参数相同。
  cpu_utilization
    integer    cpu利用率，仅当任务类型为SESSION_ACTIVE_MAX_COUNT时，返回该值且与请求参数相同。
  limit_task_rule_info_list.[N].node_id
    string    节点id。
  limit_task_rule_info_list.[N].rule_id
    string    规则id。
  limit_task_rule_info_list.[N].status
    string    状态，当前支持：CREATING，UPDATEING，DELETING，WAIT_EXCUTE，EXCUTING，TIME_OVER，DELETED，CREATE_FAILED，UPDATE_FAILED，DELETE_FAILED，EXCEPTION。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "end_time": "2023-06-07T01:47:20+0800",
  "limit_count": 10000,
  "limit_task_rule_info_list": [
    {
      "node_id": "test1",
      "rule_id": 9,
      "status": "WAIT_EXCUTE"
    }
  ],
  "limit_type": "SQL_ID",
  "parallel_size": 100,
  "rule_name": "dsa48119d86512e0000bin066a1a27",
  "start_time": "2023-06-06T01:47:20+0800",
  "task_name": "test1",
  "task_running_time": 1000
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
