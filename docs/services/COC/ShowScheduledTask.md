# ShowScheduledTask

根据ID查询定时运维任务详情。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/schedule/task/{{task_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    ID of ScheduledTask
```

## 请求示例

```bash
hcloud COC ShowScheduledTask --cli-profile=profileName --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    任务ID
  enterprise_project_id
    string    企业项目id
  name
    string    任务名称
  agency_name
    string    委托名称
  trigger_time.time_zone
    string    时区
  trigger_time.policy
    string    策略
  trigger_time.single_scheduled_time
    integer    单次执行的执行时间戳
  trigger_time.periodic_scheduled_time
    string    周期执行的执行当天的时间 "00:00:00"
  trigger_time.period
    string    周期执行时的具体星期列表按逗号分割, 如星期日为"1",星期一为"2"
  trigger_time.cron
    string    cron表达式
  trigger_time.scheduled_close_time
    integer    定时任务规则截止日期时间戳
  version_no
    string    版本号
  task_type
    object    任务类型
  associated_task_id
    string    关联任务ID（脚本ID/作业ID）
  associated_task_name
    string    关联任务名称（脚本名称/作业名称）
  associated_task_name_en
    string    关联任务名称(英文)（脚本名称/作业名称）
  associated_task_type
    string    关联任务的类型
  runbook_instance_mode
    string    作业实例模式
  risk_level
    string    风险等级
  input_param
    string    执行参数，值为json串
  enable_approve
    boolean    是否开启入库人工审核
  reviewer_notification.policy
    string    通知策略
  reviewer_notification.notification_endpoint_type
    string    通知对象类型
  reviewer_notification.schedule_scene_id
    string    排班场景ID
  reviewer_notification.schedule_role_id
    string    排班角色ID
  reviewer_notification.recipients
    string    消息接收人
  reviewer_notification.protocol
    string    通知渠道
  created_user_name
    string    创建人昵称
  reviewer_user_name
    string    审核人昵称
  approve_status
    object    审批状态
  approve_comments
    string    审批意见
  target_instances
    string    目标节点json串
  enable_message_notification
    boolean    是否启用消息通知
  message_notification.policy
    string    通知策略
  message_notification.notification_endpoint_type
    string    通知对象类型
  message_notification.schedule_scene_id
    string    排班场景ID
  message_notification.schedule_role_id
    string    排班角色ID
  message_notification.recipients
    string    消息接收人
  message_notification.protocol
    string    通知渠道
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agency_name": "string",
  "approve_comments": "string",
  "approve_status": {},
  "associated_task_id": "string",
  "associated_task_name": "string",
  "associated_task_name_en": "string",
  "associated_task_type": null,
  "created_user_name": "string",
  "enable_approve": true,
  "enable_message_notification": true,
  "enterprise_project_id": "string",
  "id": "string",
  "input_param": "string",
  "message_notification": {
    "notification_endpoint_type": "USER",
    "policy": "START_EXECUTION",
    "protocol": "DEFAULT",
    "recipients": "string",
    "schedule_role_id": "string",
    "schedule_scene_id": "string"
  },
  "name": "string",
  "reviewer_notification": {
    "notification_endpoint_type": "USER",
    "policy": "START_EXECUTION",
    "protocol": "DEFAULT",
    "recipients": "string",
    "schedule_role_id": "string",
    "schedule_scene_id": "string"
  },
  "reviewer_user_name": "string",
  "risk_level": "string",
  "runbook_instance_mode": "string",
  "target_instances": "string",
  "task_type": {},
  "trigger_time": {
    "cron": "0 15 10 ? * *",
    "period": "1,2,3,5,6",
    "periodic_scheduled_time": "00:00:00",
    "policy": "PERIODIC",
    "scheduled_close_time": 1683772662000,
    "single_scheduled_time": 1683772662000,
    "time_zone": "string"
  },
  "version_no": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
