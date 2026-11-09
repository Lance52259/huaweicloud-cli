# UpdateScheduledTask

修改定时运维任务。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`PUT /v1/schedule/task/{{task_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --task_id
    required    string    path    ID of ScheduledTask
  --associated_task_id
    required    string    body    关联任务ID（脚本ID/作业ID）
  --associated_task_name
    required    string    body    关联任务名称（脚本名称/作业名称）
  --associated_task_type
    required    string    body    关联任务的类型
  --enable_approve
    required    boolean    body    是否开启入库人工审核
  --enable_message_notification
    required    boolean    body    是否启用消息通知
  --input_param.{*}
    required    string    body    执行参数，值为json串
  --name
    required    string    body    任务名称
  --risk_level
    required    string    body    风险等级
  --target_instances.[N].order_no
    required    integer    body    步骤号
  --target_instances.[N].target_selection
    required    string    body    目标选择方式，枚举值：ALL 全部实例，MANUAL 手动选择, NONE
  --task_type
    required    string    body    任务类型
  --trigger_time.policy
    required    string    body    策略
  --trigger_time.time_zone
    required    string    body    时区
  --version_no
    required    string    body    版本号
  --agency_name
    optional    string    body    委托名称
  --associated_task_enterprise_project_id
    optional    string    body    关联任务的企业项目ID
  --associated_task_name_en
    optional    string    body    关联任务名称(英文)（脚本名称/作业名称）
  --enterprise_project_id
    optional    string    body    企业项目id
  --message_notification.notification_endpoint_type
    optional    string    body    通知对象类型
  --message_notification.policy
    optional    string    body    通知策略
  --message_notification.protocol
    optional    string    body    通知渠道
  --message_notification.recipients
    optional    string    body    消息接收人
  --message_notification.schedule_role_id
    optional    string    body    排班角色ID
  --message_notification.schedule_scene_id
    optional    string    body    排班场景ID
  --reviewer_notification.notification_endpoint_type
    optional    string    body    通知对象类型
  --reviewer_notification.policy
    optional    string    body    通知策略
  --reviewer_notification.protocol
    optional    string    body    通知渠道
  --reviewer_notification.recipients
    optional    string    body    消息接收人
  --reviewer_notification.schedule_role_id
    optional    string    body    排班角色ID
  --reviewer_notification.schedule_scene_id
    optional    string    body    排班场景ID
  --reviewer_user_name
    optional    string    body    审核人昵称
  --runbook_instance_mode
    optional    string    body    作业实例模式
  --target_instances.[N].batch_strategy
    optional    string    body    实例分批策略(AUTO_BATCH,MANUAL_BATCH,NONE)
  --target_instances.[N].target_instances
    optional    string    body    实例信息
  --target_instances.[N].target_resource.app_name
    optional    string    body    应用名称（层级关系用.隔开）
  --target_instances.[N].target_resource.id
    optional    string    body    资源id
  --target_instances.[N].target_resource.params.[N].key
    optional    string    body    参数名
  --target_instances.[N].target_resource.params.[N].value
    optional    string    body    参数值
  --target_instances.[N].target_resource.region_id
    optional    string    body    region（应用关联region）
  --target_instances.[N].target_resource.type
    optional    string    body    资源类型(REGION, APPLICATION)
  --ticket_infos.[N].scope_id
    optional    string    body    region id
  --ticket_infos.[N].target_id
    optional    string    body    四号单关联的应用id
  --ticket_infos.[N].ticket_id
    optional    string    body    四号单id
  --ticket_infos.[N].ticket_type
    optional    string    body    四号单类型，可选CHANGE/INCIDENT/ALARM/WARROOM
  --trigger_time.cron
    optional    string    body    cron表达式
  --trigger_time.period
    optional    string    body    周期执行时的具体星期列表按逗号分割, 如星期日为"1",星期一为"2"
  --trigger_time.periodic_scheduled_time
    optional    string    body    周期执行的执行当天的时间 "00:00:00"
  --trigger_time.scheduled_close_time
    optional    integer    body    定时任务规则截止日期时间戳
  --trigger_time.single_scheduled_time
    optional    integer    body    单次执行的执行时间戳
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC UpdateScheduledTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC UpdateScheduledTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agency_name": "string",
    "associated_task_enterprise_project_id": "string",
    "associated_task_id": "Customization",
    "associated_task_name": "string",
    "associated_task_name_en": "string",
    "associated_task_type": "COMMUNAL",
    "enable_approve": true,
    "enable_message_notification": true,
    "enterprise_project_id": "string",
    "input_param": {
      "{*}": "value"
    },
    "message_notification": {
      "notification_endpoint_type": "USER",
      "policy": "START_EXECUTION",
      "protocol": "DEFAULT",
      "recipients": "string",
      "schedule_role_id": "string",
      "schedule_scene_id": "string"
    },
    "name": "patch_scan_job",
    "reviewer_notification": {
      "notification_endpoint_type": "USER",
      "policy": "START_EXECUTION",
      "protocol": "DEFAULT",
      "recipients": "string",
      "schedule_role_id": "string",
      "schedule_scene_id": "string"
    },
    "reviewer_user_name": "string",
    "risk_level": "HIGH",
    "runbook_instance_mode": "SAME",
    "target_instances": [
      {
        "batch_strategy": "AUTO_BATCH",
        "order_no": 0,
        "target_instances": "string",
        "target_resource": {
          "app_name": "COC-CDR.COC-CDR_component.分组01",
          "id": "cn-north-7",
          "params": [
            {
              "key": "name",
              "value": "张三"
            }
          ],
          "region_id": "cn-north-7",
          "type": "region"
        },
        "target_selection": "ALL"
      }
    ],
    "task_type": "RUNBOOK",
    "ticket_infos": [
      {
        "scope_id": "cn-north-7",
        "target_id": "64db3cb747c26529355eb32f",
        "ticket_id": "CM202405221739540119523656",
        "ticket_type": "CHANGE"
      }
    ],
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
  },
  "path": {
    "task_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC UpdateScheduledTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
