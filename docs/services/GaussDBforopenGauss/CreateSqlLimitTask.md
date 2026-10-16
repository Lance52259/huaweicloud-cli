# CreateSqlLimitTask

根据具体范围和类型，进行限流任务的创建。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3.1/{{project_id}}/instances/{{instance_id}}/limit-task`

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
  --limit_type
    required    string    body    **参数解释**:
    限流类型。
    **约束限制**:
    不涉及。
    **取值范围**:
    - 当“task_scope”为SQL时，可选SQL_ID、SQL_TYPE类型。
    - 当“task_scope”为SESSION时，可选SESSION_ACTIVE_MAX_COUNT类型。
    
    **默认取值**:
    不涉及。
  --parallel_size
    required    integer    body    **参数解释**:
    并发数。
    **约束限制**:
    不涉及。
    **取值范围**:
    大于等于零的整数，取值范围[0, 2147483647]。
    **默认取值**:
    不涉及。
  --task_name
    required    string    body    **参数解释**:
    限流任务名。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能为英文字母大小写，下划线，数字和$符，最大长度为100个字符。
    **默认取值**:
    不涉及。
  --task_scope
    required    string    body    **参数解释**:
    限流任务范围，目前支持SQL、SESSION级别范围。
    **约束限制**:
    不涉及。
    **取值范围**:
    - SQL
    - SESSION
    
    **默认取值**:
    不涉及。
  --cpu_utilization
    optional    integer    body    **参数解释**:
    CPU利用率阈值。
    **约束限制**:
    如果“limit_type”为SESSION_ACTIVE_MAX_COUNT，必传。不支持和内存利用率阈值同时为0，如果选择只限制CPU、内存中的其中一个，则另一个必须传值0。
    **取值范围**:
    整数，取值范围[0,100）。
    **默认取值**:
    不涉及。
  --databases
    optional    string    body    **参数解释**:
    数据库名称，限流只对指定的数据库生效，多个数据库名称用英文逗号分割。
    **约束限制**:
    当“limit_type”为SQL_TYPE类型时，databases参数必选。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --end_time
    optional    string    body    **参数解释**:
    任务结束时间。
    **约束限制**:
    当“task_scope”为SQL时必传。
    **取值范围**:
    大于任务开始时间，格式必须为yyyy-mm-ddThh:mm:ssZ，当前时间指UTC时间。
    **默认取值**:
    不涉及。
  --key_words
    optional    string    body    **参数解释**:
    关键词。
    **约束限制**:
    当且仅当“limit_type”为SQL_TYPE时，必传。
    **取值范围**:
    多个关键词以逗号隔开，数量范围为[2，100]个，每个关键词长度范围[2，64]位，关键词不允许包含 " 或 \ 或 {} 或 null值以及非首尾的空格符。
    **默认取值**:
    不涉及。
  --limit_type_value
    optional    string    body    **参数解释**:
    限流类型值。
    **约束限制**:
    不涉及。
    **取值范围**:
    - 当“limit_type”为SQL_ID类型时，该值为选中模板的sql_id。
    - 当“limit_type”为SQL_TYPE类型时，值为SQL类型，目前支持select，update，insert，delete，merge。
    - 当“limit_type”为SESSION_ACTIVE_MAX_COUNT类型时，只支持CPU_OR_MEMORY一种值。
    
    **默认取值**:
    不涉及。
  --memory_utilization
    optional    integer    body    **参数解释**:
    内存利用率阈值。
    **约束限制**:
    如果“limit_type”为SESSION_ACTIVE_MAX_COUNT，必传。不支持和CPU利用率阈值同时为0，如果选择只限制CPU、内存中的其中一个，则另一个必须传值0。
    **取值范围**:
    整数，取值范围[0,100）。
    **默认取值**:
    不涉及。
  --node_infos.[N].node_id
    optional    string    body    **参数解释**:
    节点ID。
    **约束限制**:
    必须是当前实例的某一个节点ID。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --node_infos.[N].sql_ids.[N]
    optional    array<string>    body    **参数解释**:
    该节点执行的SQL语句ID。
    **约束限制**:
    每个节点最多可以下发的SQL ID数量不可以超过10。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --sql_model
    optional    string    body    **参数解释**:
    SQL模板。
    **约束限制**:
    如果“limit_type”为SQLID，必传。
    **取值范围**:
    不涉及。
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
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss CreateSqlLimitTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss CreateSqlLimitTask --skeleton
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
        "sql_ids": [
          {}
        ]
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
hcloud GaussDBforopenGauss CreateSqlLimitTask --cli-profile=profileName --cli-jsonInput=request.json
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
