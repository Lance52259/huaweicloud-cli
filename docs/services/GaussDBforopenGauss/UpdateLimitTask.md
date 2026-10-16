# UpdateLimitTask

根据新的条件进行限流任务的更新

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/limit-task/{{task_id}}`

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
  --cpu_utilization
    optional    integer    body    cpu利用率阈值，正整数，取值范围[0,100）,如果类型为SESSION_ACTIVE_MAX_COUNT，必传，不支持和内存利用率阈值同时为0，如果选择只限制CPU、内存中的其中一个，则另一个必须传值0。
  --databases
    optional    string    body    CN节点数据库组，每个数据库字符串以逗号形式隔开。
  --end_time
    optional    string    body    任务结束时间,格式为yyyy-mm-ddThh:mm:ssZ，大于任务开始时间，当前时间指UTC时间，SQL范围必传。
  --key_words
    optional    string    body    关键词，当且仅当类型为SQL_TYPE，必传，多个关键词以逗号隔开，数量范围为[2，100]个，每个关键词长度范围[2，64]位，关键词不允许包含 " 或 \ 或 {} 或 null值 以及非首尾的空格符。
  --memory_utilization
    optional    integer    body    内存利用率阈值，正整数，取值范围[0,100）,如果类型为SESSION_ACTIVE_MAX_COUNT，必传，不支持和cpu利用率阈值同时为0，如果选择只限制CPU、内存中的其中一个，则另一个必须传值0。
  --parallel_size
    optional    integer    body    并发数，大于等于零的正整数，取值范围[0, 2147483647]。
  --start_time
    optional    string    body    任务开始时间，格式为yyyy-mm-ddThh:mm:ssZ，如果存在更改，需大于当前时间前俩分钟，当前时间指UTC时，SQL范围必传。
  --task_name
    optional    string    body    限流任务名，只能为英文字母大小写，下划线，数字和$符，最大长度为100个字符。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss UpdateLimitTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss UpdateLimitTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cpu_utilization": 1,
    "databases": "value",
    "end_time": "value",
    "key_words": "value",
    "memory_utilization": 1,
    "parallel_size": 1,
    "start_time": "value",
    "task_name": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "task_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss UpdateLimitTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    限流任务ID。
  databases
    string    CN节点数据库组,每个数据库字符串以逗号形式隔开，仅当任务类型为SQL_TYPE时，返回该值且与请求参数相同。
  task_name
    string    限流任务名，与请求参数相同。
  key_words
    string    关键词，仅当任务类型为SQL_TYPE时，返回该值且与请求参数相同。
  parallel_size
    integer    并发数，与请求参数相同。
  start_time
    string    限流任务开始时间，格式为yyyy-mm-ddThh:mm:ssZ，当前时间指UTC时间，SQL范围返回该值。
  end_time
    string    限流任务结束时间，格式为yyyy-mm-ddThh:mm:ssZ，当前时间指UTC时间，SQL范围返回该值。
  cpu_utilization
    integer    cpu利用率，仅当任务类型为SESSION_ACTIVE_MAX_COUNT时，返回该值且只保留正整数。
  memory_utilization
    integer    内存利用率，仅当任务类型为SESSION_ACTIVE_MAX_COUNT时，返回该值且只保留正整数。
  rule_name
    string    规则名。
  job_id
    string    工作流ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "limit_task": [
    {
      "end_time": "2023-06-07T01:47:20+0800",
      "parallel_size": 100,
      "start_time": "2023-06-06T01:47:20+0800",
      "task_id": "59b6a1a278844ac48119d86512e0000",
      "task_name": "test1"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
