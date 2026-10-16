# UpdateSqlLimitTask

根据新的条件进行SQL限流任务的更新。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`PUT /v3.1/{{project_id}}/instances/{{instance_id}}/limit-task/{{task_id}}`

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
  --task_id
    required    string    path    **参数解释**:
    限流任务ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --node_id
    required    string    body    **参数解释**:
    限流任务所在的节点ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --cpu_utilization
    optional    integer    body    **参数解释**:
    CPU利用率阈值。
    **约束限制**:
    如果“limit_type”为SESSION_ACTIVE_MAX_COUNT，与内存利用率两者至少传一个。
    **取值范围**:
    整数，取值范围[0,100）。
    **默认取值**:
    不涉及。
  --databases
    optional    string    body    **参数解释**:
    CN节点数据库组。
    **约束限制**:
    不涉及。
    **取值范围**:
    每个数据库字符串以逗号形式隔开。
    **默认取值**:
    不涉及。
  --end_time
    optional    string    body    **参数解释**:
    任务结束时间。
    **约束限制**:
    当“task_scope”为SQL时必传。
    **取值范围**:
    格式为yyyy-mm-ddThh:mm:ssZ，大于任务开始时间，当前时间指UTC时间。
    **默认取值**:
    不涉及。
  --key_words
    optional    string    body    **参数解释**:
    关键词。
    **约束限制**:
    当且仅当“limit_type”为SQL_TYPE，选传。
    **取值范围**:
    多个关键词以逗号隔开，最大长度为64位，最大关键词数量为100个。
    **默认取值**:
    不涉及。
  --memory_utilization
    optional    integer    body    **参数解释**:
    内存利用率阈值。
    **约束限制**:
    如果“limit_type”为SESSION_ACTIVE_MAX_COUNT，与CPU利用率两者至少传一个。
    **取值范围**:
    整数，取值范围[0,100）。
    **默认取值**:
    不涉及。
  --parallel_size
    optional    integer    body    **参数解释**:
    并发数。
    **约束限制**:
    不涉及。
    **取值范围**:
    大于等于零的整数。
    **默认取值**:
    不涉及。
  --start_time
    optional    string    body    **参数解释**:
    任务开始时间，如果该值小于当前时间，会取当前时间的前两分钟。
    **约束限制**:
    当“task_scope”为SQL时必传。
    **取值范围**:
    格式必须为yyyy-mm-ddThh:mm:ssZ，当前时间指UTC时间。
    **默认取值**:
    不涉及。
  --task_name
    optional    string    body    **参数解释**:
    限流任务名。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能为英文字母大小写，下划线，数字和$符。
    **默认取值**:
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss UpdateSqlLimitTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss UpdateSqlLimitTask --skeleton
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
    "node_id": "value",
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
hcloud GaussDBforopenGauss UpdateSqlLimitTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    **参数解释**:
    工作流ID。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "d8819ac11297598d06e591b5786aab86"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
