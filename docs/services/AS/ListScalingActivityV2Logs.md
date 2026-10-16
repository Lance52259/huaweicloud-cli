# ListScalingActivityV2Logs

根据输入条件过滤查询伸缩活动日志，支持查询实例伸缩、ELB迁移、实例备用等类型活动。查询结果分页显示。查询伸缩活动日志V2版本与V1版本区别在于，V2版本展示了更详细的实例伸缩日志，如ELB迁移日志，实例备用日志信息。可根据起始时间，截止时间，起始行号，记录数，伸缩活动类型等作为条件过滤查询。若不加过滤条件默认查询最多20条伸缩活动日志信息。

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`GET /autoscaling-api/v2/{{project_id}}/scaling_activity_log/{{scaling_group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scaling_group_id
    required    string    path    伸缩组ID。
  --end_time
    optional    string    query    查询的截止时间，格式是“yyyy-MM-ddThh:mm:ssZ”。
  --limit
    optional    integer    query    查询记录数，默认20，最大100。
  --log_id
    optional    string    query    伸缩活动日志ID
  --start_number
    optional    integer    query    查询的起始行号，默认为0。
  --start_time
    optional    string    query    查询的起始时间，格式是“yyyy-MM-ddThh:mm:ssZ”。
  --status
    optional    string    query    查询的伸缩活动状态：SUCCESS：成功；FAIL：失败；DOING：伸缩中
  --type
    optional    string    query    查询的伸缩活动类型（查询多类型使用逗号分隔）：
    - NORMAL：普通伸缩活动
    - MANNUAL_REMOVE：从伸缩组手动移除实例
    - MANNUAL_DELETE：从伸缩组手动移除并删除实例
    - MANNUAL_ADD：实例手动加入伸缩组。
    - ELB_CHECK_DELETE：ELB检查移除并删除实例。
    - AUDIT_CHECK_DELETE：通过审计openstack移除并删除实例。
    - DIFF：期望实例数与实际实例数不一致。
    - MODIFY_ELB：LB迁移。
    - ENTER_STANDBY：实例转入备用。
    - EXIT_STANDBY：实例移出备用。
```

## 请求示例

1. 执行 `hcloud AS ListScalingActivityV2Logs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AS ListScalingActivityV2Logs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "scaling_group_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "log_id": "value",
    "start_number": 1,
    "start_time": "value",
    "status": "value",
    "type": "value"
  }
}
```

```bash
hcloud AS ListScalingActivityV2Logs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_number
    integer    总记录数。
  start_number
    integer    查询的其实行号。
  limit
    integer    查询记录数。
  scaling_activity_log.[N].status
    string    伸缩活动状态：SUCCESS：成功。FAIL：失败。DOING：伸缩过程中。
  scaling_activity_log.[N].start_time
    string    伸缩活动触发时间，遵循UTC时间。
  scaling_activity_log.[N].end_time
    string    伸缩活动结束时间，遵循UTC时间。
  scaling_activity_log.[N].id
    string    伸缩活动日志ID。
  scaling_activity_log.[N].instance_removed_list.[N].instance_name
    string    云服务器名称。
  scaling_activity_log.[N].instance_removed_list.[N].instance_id
    string    云服务器id。
  scaling_activity_log.[N].instance_removed_list.[N].failed_reason
    string    实例伸缩失败原因。
  scaling_activity_log.[N].instance_removed_list.[N].failed_details
    string    实例伸缩失败详情。
  scaling_activity_log.[N].instance_removed_list.[N].instance_config
    string    实例配置信息。
  scaling_activity_log.[N].instance_deleted_list.[N].instance_name
    string    云服务器名称。
  scaling_activity_log.[N].instance_deleted_list.[N].instance_id
    string    云服务器id。
  scaling_activity_log.[N].instance_deleted_list.[N].failed_reason
    string    实例伸缩失败原因。
  scaling_activity_log.[N].instance_deleted_list.[N].failed_details
    string    实例伸缩失败详情。
  scaling_activity_log.[N].instance_deleted_list.[N].instance_config
    string    实例配置信息。
  scaling_activity_log.[N].instance_added_list.[N].instance_name
    string    云服务器名称。
  scaling_activity_log.[N].instance_added_list.[N].instance_id
    string    云服务器id。
  scaling_activity_log.[N].instance_added_list.[N].failed_reason
    string    实例伸缩失败原因。
  scaling_activity_log.[N].instance_added_list.[N].failed_details
    string    实例伸缩失败详情。
  scaling_activity_log.[N].instance_added_list.[N].instance_config
    string    实例配置信息。
  scaling_activity_log.[N].instance_failed_list.[N].instance_name
    string    云服务器名称。
  scaling_activity_log.[N].instance_failed_list.[N].instance_id
    string    云服务器id。
  scaling_activity_log.[N].instance_failed_list.[N].failed_reason
    string    实例伸缩失败原因。
  scaling_activity_log.[N].instance_failed_list.[N].failed_details
    string    实例伸缩失败详情。
  scaling_activity_log.[N].instance_failed_list.[N].instance_config
    string    实例配置信息。
  scaling_activity_log.[N].instance_standby_list.[N].instance_name
    string    云服务器名称。
  scaling_activity_log.[N].instance_standby_list.[N].instance_id
    string    云服务器id。
  scaling_activity_log.[N].instance_standby_list.[N].failed_reason
    string    实例伸缩失败原因。
  scaling_activity_log.[N].instance_standby_list.[N].failed_details
    string    实例伸缩失败详情。
  scaling_activity_log.[N].instance_standby_list.[N].instance_config
    string    实例配置信息。
  scaling_activity_log.[N].scaling_value
    integer    伸缩活动中变化（增加或减少）的云服务器数量。
  scaling_activity_log.[N].description
    string    伸缩活动的描述信息。
  scaling_activity_log.[N].instance_value
    integer    伸缩组当前instance值。
  scaling_activity_log.[N].desire_value
    integer    伸缩活动最终desire值。
  scaling_activity_log.[N].lb_bind_success_list.[N].lbaas_listener.listener_id
    string    监听器ID。
  scaling_activity_log.[N].lb_bind_success_list.[N].lbaas_listener.pool_id
    string    后端云服务器组ID。
  scaling_activity_log.[N].lb_bind_success_list.[N].lbaas_listener.protocol_port
    integer    后端协议端口，指后端云服务器监听的端口。
  scaling_activity_log.[N].lb_bind_success_list.[N].lbaas_listener.weight
    integer    权重，指后端云服务器分发得到请求的数量比例。
  scaling_activity_log.[N].lb_bind_success_list.[N].listener
    string    经典型负载均衡器信息
  scaling_activity_log.[N].lb_bind_success_list.[N].failed_reason
    string    负载均衡器迁移失败原因。
  scaling_activity_log.[N].lb_bind_success_list.[N].failed_details
    string    负载均衡器迁移失败详情。
  scaling_activity_log.[N].lb_bind_failed_list.[N].lbaas_listener.listener_id
    string    监听器ID。
  scaling_activity_log.[N].lb_bind_failed_list.[N].lbaas_listener.pool_id
    string    后端云服务器组ID。
  scaling_activity_log.[N].lb_bind_failed_list.[N].lbaas_listener.protocol_port
    integer    后端协议端口，指后端云服务器监听的端口。
  scaling_activity_log.[N].lb_bind_failed_list.[N].lbaas_listener.weight
    integer    权重，指后端云服务器分发得到请求的数量比例。
  scaling_activity_log.[N].lb_bind_failed_list.[N].listener
    string    经典型负载均衡器信息
  scaling_activity_log.[N].lb_bind_failed_list.[N].failed_reason
    string    负载均衡器迁移失败原因。
  scaling_activity_log.[N].lb_bind_failed_list.[N].failed_details
    string    负载均衡器迁移失败详情。
  scaling_activity_log.[N].lb_unbind_success_list.[N].lbaas_listener.listener_id
    string    监听器ID。
  scaling_activity_log.[N].lb_unbind_success_list.[N].lbaas_listener.pool_id
    string    后端云服务器组ID。
  scaling_activity_log.[N].lb_unbind_success_list.[N].lbaas_listener.protocol_port
    integer    后端协议端口，指后端云服务器监听的端口。
  scaling_activity_log.[N].lb_unbind_success_list.[N].lbaas_listener.weight
    integer    权重，指后端云服务器分发得到请求的数量比例。
  scaling_activity_log.[N].lb_unbind_success_list.[N].listener
    string    经典型负载均衡器信息
  scaling_activity_log.[N].lb_unbind_success_list.[N].failed_reason
    string    负载均衡器迁移失败原因。
  scaling_activity_log.[N].lb_unbind_success_list.[N].failed_details
    string    负载均衡器迁移失败详情。
  scaling_activity_log.[N].lb_unbind_failed_list.[N].lbaas_listener.listener_id
    string    监听器ID。
  scaling_activity_log.[N].lb_unbind_failed_list.[N].lbaas_listener.pool_id
    string    后端云服务器组ID。
  scaling_activity_log.[N].lb_unbind_failed_list.[N].lbaas_listener.protocol_port
    integer    后端协议端口，指后端云服务器监听的端口。
  scaling_activity_log.[N].lb_unbind_failed_list.[N].lbaas_listener.weight
    integer    权重，指后端云服务器分发得到请求的数量比例。
  scaling_activity_log.[N].lb_unbind_failed_list.[N].listener
    string    经典型负载均衡器信息
  scaling_activity_log.[N].lb_unbind_failed_list.[N].failed_reason
    string    负载均衡器迁移失败原因。
  scaling_activity_log.[N].lb_unbind_failed_list.[N].failed_details
    string    负载均衡器迁移失败详情。
  scaling_activity_log.[N].type
    string    伸缩组活动类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
