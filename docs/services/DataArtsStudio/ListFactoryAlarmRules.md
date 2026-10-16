# ListFactoryAlarmRules

查询通知规则列表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/factory/alarm/rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --ding_name
    optional    string    query    钉钉机器人名称。
  --limit
    optional    integer    query    分页返回结果，指定每页最大记录数。范围[1,100]，默认为10。
    
    默认值：10
  --name
    optional    string    query    作业/规则名称。
  --offset
    optional    integer    query    分页列表的页数，默认值为0。取值范围大于等于0。
  --remind_type
    optional    integer    query    通知类型：
    
    - 0：运行成功。
    - 1：运行异常/失败。
    - 3：未完成。
    - 4：资源繁忙。
    - 5：基线任务异常。
    - 6：基线预警。
    - 7：基线破线。
    - 8：基线加剧。
    - 9：保障作业预警时间未完成。
    - 10：保障作业承诺时间未完成。
    - 11：保障作业失败。
    - 12：周期未完成。
    - 13：运行取消。
    - 14：失败作业重跑成功。
    - 15：作业改动。
    默认查询所有状态。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListFactoryAlarmRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListFactoryAlarmRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "ding_name": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "remind_type": 1
  }
}
```

```bash
hcloud DataArtsStudio ListFactoryAlarmRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alarm_rules_items_details.[N].name
    string    作业名称。
  alarm_rules_items_details.[N].id
    integer    ID，与业务无关。
  alarm_rules_items_details.[N].node_id
    integer    作业ID/节点任务ID。
  alarm_rules_items_details.[N].remind_type
    integer    通知类型，0:完成;1:运行异常;3:未完成; 4:资源繁忙; 5-11基线相关的告警。
  alarm_rules_items_details.[N].topic_name
    string    租户创建的smn服务的topic名称。
  alarm_rules_items_details.[N].urn
    string    topic对应URN。
  alarm_rules_items_details.[N].notify_type
    integer    节点类型，1:作业; 2: 节点任务; 3: 基线任务。
  alarm_rules_items_details.[N].display_number
    string    责任人电话。
  alarm_rules_items_details.[N].callee_number
    string    被叫方的电话。
  alarm_rules_items_details.[N].complete_time
    string    完成时间。
  alarm_rules_items_details.[N].create_time
    integer    创建时间。
  alarm_rules_items_details.[N].use_flag
    integer    开关。
  alarm_rules_items_details.[N].create_user
    string    创建人。
  alarm_rules_items_details.[N].rule_name
    string    规则名称。
  alarm_rules_items_details.[N].alarm_periods.[N].complete_time
    string    任务完成时间。
  alarm_rules_items_details.[N].alarm_periods.[N].period
    integer    周期。
  alarm_rules_items_details.[N].job_directory.[N].directory_id
    string    目录ID。
  alarm_rules_items_details.[N].job_directory.[N].directory_name
    string    目录名称。
  alarm_rules_items_details.[N].node_id_list.[N]
    array<integer>    作业ID/节点任务ID。
  alarm_rules_items_details.[N].node_name_list.[N]
    array<string>    作业名称/作业名称.节点任务名称。
  alarm_rules_items_details.[N].add_mode
    string    添加类型。
  alarm_rules_items_details.[N].subject_type
    string    告警对象类型。
  alarm_rules_items_details.[N].notify_method
    string    告警方式。
  alarm_rules_items_details.[N].protocol
    string    终端协议。
  alarm_rules_items_details.[N].other_persons
    string    抄送人。
  alarm_rules_items_details.[N].max_send_times
    integer    最大通知次数。
  alarm_rules_items_details.[N].send_interval
    integer    最小通知间隔，单位分钟。
  alarm_rules_items_details.[N].duty_schedule_id
    integer    值班表id。
  alarm_rules_items_details.[N].smn_config_id
    string    smn配置id。
  alarm_rules_items_details.[N].enable_recovery
    boolean    是否启用恢复通知，为true时作业恢复成功后发送恢复通知。
  alarm_rules_items_details.[N].enable_persistent_alarm
    boolean    是否启用持续告警，为true时按发送间隔重复发送告警通知。
  assurance_mission_commitment_time_not_completed_count
    integer    保障作业承诺时间未完成数量。
  assurance_mission_failed_count
    integer    保障作业失败数量。
  assurance_mission_warning_time_not_completed_count
    integer    保障作业预警时间未完成数量。
  baseline_error_count
    integer    基线作业失败数量。
  cancel_jobs_count
    integer    作业取消数量。
  exception_count
    integer    作业异常数量。
  modify_count
    integer    修改作业数量。
  multi_period_unfinished_count
    integer    多周期未完成数量。
  overload_count
    integer    资源繁忙作业数量。
  recover_jobs_count
    integer    失败作业恢复数量。
  success_count
    integer    作业成功数量。
  total
    integer    作业总数量。
  total_all
    integer    通知规则数量。
  unfinished_count
    integer    未完成作业数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_rules_items_details": [
    {
      "add_mode": "SINGLE_ADD",
      "create_time": 1760691272215,
      "create_user": "ei_dlf_l00341563",
      "id": 241,
      "name": "job_7135",
      "node_id": 935258,
      "notify_method": "SUBJECT",
      "notify_type": 0,
      "remind_type": 14,
      "topic_name": "HEHAO",
      "urn": "urn:smn:cn-north-7:62099355b894428e8916573ae635f1f9:HEHAO",
      "use_flag": 1
    },
    {
      "create_time": 1760690794536,
      "create_user": "ei_dlf_l00341563",
      "duty_schedule_id": 1,
      "enable_persistent_alarm": false,
      "enable_recovery": true,
      "id": 239,
      "max_send_times": 1,
      "name": "job_7135",
      "node_id": 935259,
      "notify_method": "DUTY_SCHEDULE",
      "notify_type": 0,
      "protocol": "[\"sms\",\"email\",\"callnotify\"]",
      "remind_type": 1,
      "send_interval": 60,
      "use_flag": 1
    },
    {
      "create_time": 1760690765236,
      "create_user": "ei_dlf_l00341563",
      "id": 237,
      "max_send_times": 1,
      "name": "job_7135",
      "node_id": 935252,
      "notify_method": "DINGDING",
      "notify_type": 0,
      "remind_type": 1,
      "send_interval": 60,
      "smn_config_id": "455d4dea49502f1d2042c5c726896e23",
      "use_flag": 1
    },
    {
      "alarm_periods": [
        {
          "complete_time": "00:00",
          "period": 1
        },
        {
          "complete_time": "01:00",
          "period": 2
        }
      ],
      "create_time": 1760689768593,
      "create_user": "ei_dlf_l00341563",
      "id": 231,
      "node_id": -2,
      "node_id_list": [
        935252
      ],
      "node_name_list": [
        "job_7135"
      ],
      "notify_method": "OWNER",
      "notify_type": 0,
      "other_persons": "[\"admin_01\",\"arongtest002\"]",
      "protocol": "[\"sms\",\"callnotify\",\"email\"]",
      "remind_type": 12,
      "rule_name": "ttttt",
      "use_flag": 1
    }
  ],
  "assurance_mission_commitment_time_not_completed_count": 0,
  "assurance_mission_failed_count": 0,
  "assurance_mission_warning_time_not_completed_count": 0,
  "baseline_error_count": 0,
  "cancel_jobs_count": 1,
  "exception_count": 4,
  "modify_count": 0,
  "multi_period_unfinished_count": 1,
  "overload_count": 0,
  "recover_jobs_count": 3,
  "success_count": 1,
  "total": 4,
  "total_all": 4,
  "unfinished_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLF.5013",
  "error_msg": "The request param is invalid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
