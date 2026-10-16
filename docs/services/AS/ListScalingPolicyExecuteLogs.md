# ListScalingPolicyExecuteLogs

根据输入条件过滤查询策略执行的历史记录。查询结果分页显示。可根据日志ID，伸缩资源类型，伸缩资源ID，策略执行类型，查询额起始，查询截止时间，查询起始行号，查询记录数进行条件过滤查询。若不加过滤条件默认查询最多20条策略执行日志信息。

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`GET /autoscaling-api/v1/{{project_id}}/scaling_policy_execute_log/{{scaling_policy_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scaling_policy_id
    required    string    path    伸缩策略ID。
  --end_time
    optional    string    query    查询的截止时间，格式是“yyyy-MM-ddThh:mm:ssZ”。
  --execute_type
    optional    string    query    策略执行类型：SCHEDULED：自动触发（定时）。RECURRENCE：自动触发（周期）。ALARM：自动触发（告警）。MANUAL：手动触发。
  --limit
    optional    integer    query    查询记录数，默认20，最大100。
  --log_id
    optional    string    query    日志ID。
  --scaling_resource_id
    optional    string    query    伸缩资源ID。
  --scaling_resource_type
    optional    string    query    伸缩资源类型：伸缩组：SCALING_GROUP。带宽：BANDWIDTH
  --start_number
    optional    integer    query    查询的起始行号，默认为0。
  --start_time
    optional    string    query    查询的起始时间，格式是“yyyy-MM-ddThh:mm:ssZ”。
```

## 请求示例

1. 执行 `hcloud AS ListScalingPolicyExecuteLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AS ListScalingPolicyExecuteLogs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "scaling_policy_id": "value"
  },
  "query": {
    "end_time": "value",
    "execute_type": "value",
    "limit": 1,
    "log_id": "value",
    "scaling_resource_id": "value",
    "scaling_resource_type": "value",
    "start_number": 1,
    "start_time": "value"
  }
}
```

```bash
hcloud AS ListScalingPolicyExecuteLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_number
    integer    总记录数。
  start_number
    integer    查询的起始行号。
  limit
    integer    查询记录数。
  scaling_policy_execute_log.[N].status
    string    策略执行状态：SUCCESS：成功。FAIL：失败。EXECUTING：执行中
  scaling_policy_execute_log.[N].failed_reason
    string    策略执行失败原因。
  scaling_policy_execute_log.[N].execute_type
    string    策略执行类型：SCHEDULE：自动触发（定时）。RECURRENCE：自动触发（周期）。ALARM：自动警告（告警）。MANUAL：手动触发
  scaling_policy_execute_log.[N].execute_time
    string    策略执行时间，遵循UTC时间。
  scaling_policy_execute_log.[N].id
    string    策略执行日志ID。
  scaling_policy_execute_log.[N].tenant_id
    string    租户id。
  scaling_policy_execute_log.[N].scaling_policy_id
    string    伸缩策略ID。
  scaling_policy_execute_log.[N].scaling_resource_type
    string    伸缩资源类型：伸缩组：SCALING_GROUP 带宽：BANDWIDTH
  scaling_policy_execute_log.[N].scaling_resource_id
    string    伸缩资源ID。
  scaling_policy_execute_log.[N].old_value
    string    伸缩原始值。
  scaling_policy_execute_log.[N].desire_value
    string    伸缩目标值。
  scaling_policy_execute_log.[N].limit_value
    string    操作限制。当scaling_resource_type为BANDWIDTH时，且operation不为SET时，limit_value生效，单位为Mbit/s。此时，当operation为ADD时，limit_value表示最高带宽限制；当operation为REDUCE时，limit_value表示最低带宽限制。
  scaling_policy_execute_log.[N].type
    string    策略执行任务类型。ADD：添加。REMOVE：减少。SET：设置为
  scaling_policy_execute_log.[N].job_records.[N].job_name
    string    任务名称
  scaling_policy_execute_log.[N].job_records.[N].record_type
    string    记录类型。API：接口调用类型。MEG：消息类型。
  scaling_policy_execute_log.[N].job_records.[N].record_time
    string    记录时间。
  scaling_policy_execute_log.[N].job_records.[N].request
    string    请求体，仅当record_type为API时有效
  scaling_policy_execute_log.[N].job_records.[N].response
    string    返回体，仅当record_type为API时有效
  scaling_policy_execute_log.[N].job_records.[N].code
    string    返回码，仅当record_type为API时有效
  scaling_policy_execute_log.[N].job_records.[N].message
    string    消息，仅当record_type为MEG时有效
  scaling_policy_execute_log.[N].job_records.[N].job_status
    string    job执行状态：SUCCESS：成功。FAIL：失败。
  scaling_policy_execute_log.[N].meta_data.metadata_bandwidth_share_type
    string    伸缩带宽策略中带宽对应的共享类型。
  scaling_policy_execute_log.[N].meta_data.metadata_eip_id
    string    伸缩带宽策略中带宽对应的EIP的ID。
  scaling_policy_execute_log.[N].meta_data.metadataeip_address
    string    伸缩带宽策略中带宽对应的EIP地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
