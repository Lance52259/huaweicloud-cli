# CreateScheduledTask

创建定时运维任务。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/schedule/task`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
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

1. 执行 `hcloud COC CreateScheduledTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC CreateScheduledTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency_name": "value",
    "associated_task_enterprise_project_id": "value",
    "associated_task_id": "value",
    "associated_task_name": "value",
    "associated_task_name_en": "value",
    "associated_task_type": "value",
    "enable_approve": true,
    "enable_message_notification": true,
    "enterprise_project_id": "value",
    "input_param": {
      "{*}": "value"
    },
    "message_notification": {
      "notification_endpoint_type": "value",
      "policy": "value",
      "protocol": "value",
      "recipients": "value",
      "schedule_role_id": "value",
      "schedule_scene_id": "value"
    },
    "name": "value",
    "reviewer_notification": {
      "notification_endpoint_type": "value",
      "policy": "value",
      "protocol": "value",
      "recipients": "value",
      "schedule_role_id": "value",
      "schedule_scene_id": "value"
    },
    "reviewer_user_name": "value",
    "risk_level": "value",
    "runbook_instance_mode": "value",
    "target_instances": [
      {
        "batch_strategy": "value",
        "order_no": 1,
        "target_instances": "value",
        "target_resource": {
          "app_name": "value",
          "id": "value",
          "params": [
            {
              "key": "value",
              "value": "value"
            }
          ],
          "region_id": "value",
          "type": "value"
        },
        "target_selection": "value"
      }
    ],
    "task_type": "value",
    "ticket_infos": [
      {
        "scope_id": "value",
        "target_id": "value",
        "ticket_id": "value",
        "ticket_type": "value"
      }
    ],
    "trigger_time": {
      "cron": "value",
      "period": "value",
      "periodic_scheduled_time": "value",
      "policy": "value",
      "scheduled_close_time": 1,
      "single_scheduled_time": 1,
      "time_zone": "value"
    },
    "version_no": "value"
  }
}
```

```bash
hcloud COC CreateScheduledTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    响应数据
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
