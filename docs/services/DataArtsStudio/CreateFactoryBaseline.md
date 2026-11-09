# CreateFactoryBaseline

创建基线任务。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/factory/aiops/{{instance_id}}/baseline`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --instance_id
    required    string    path    DataArts Studio实例ID。
  --alarm_enable
    required    boolean    body    报警是否打开，取值为true或者false，默认为true。
  --baseline_alarm_enable
    required    boolean    body    基线报警是否打开，取值为true或者false。
  --buffer
    required    integer    body    预警余量。单位毫秒，取值范围在0到86400000之间，且必须是整数分钟级别的毫秒。
  --enable
    required    boolean    body    是否生效，取值为true或者false。默认为true。
  --name
    required    string    body    基线任务名称。只能包含：英文字母、数字、中文、中划线、下划线和点号，且长度不超过128位。
  --owner_name
    required    string    body    责任人用户名称。
  --priority
    required    integer    body    优先级，取值范围是1到5。
  --sign_enable
    required    boolean    body    基线签署是否打开，取值为true或者false。默认为false。
  --sla_hour
    required    string    body    天基线承诺小时。
  --sla_min
    required    string    body    天基线承诺分钟。
  --sla_task_ids.[N]
    required    array<string>    body    保障作业ID列表。
  --type
    required    string    body    基线任务类型。取值为 DAY和HOUR。
  --workspace_id
    required    string    body    工作空间ID。
  --event_alarm.[N]
    optional    array<string>    body    事件告警开启类型，取值为ERROR：出错，SLOW_DOWN：变慢。
  --event_smn_topics.[N].duty_schedule_name
    optional    string    body    值班表名称。
  --event_smn_topics.[N].max_send_times
    optional    integer    body    最大告警次数，取值为 [1, 50]。
  --event_smn_topics.[N].name
    optional    string    body    主题名称。
  --event_smn_topics.[N].notify_method
    optional    string    body    告警方式：主题、责任人、值班表和钉钉机器人，取值如下：
    - SUBJECT: 主题
    - OWNER： 责任人
    - DUTY_SCHEDULE: 值班表
    - DINGDING: 钉钉机器人
  --event_smn_topics.[N].other_persons
    optional    string    body    抄送人，示例：["lin","hua"]。
  --event_smn_topics.[N].protocol
    optional    string    body    告警协议：短信、邮件、电话，示例：["email"] "email"：邮件传输协议,"sms"：短信传输协议,"callnotify":语音, "dingding":个人钉钉。
  --event_smn_topics.[N].send_interval
    optional    integer    body    告警间隔，取值为[5, 60]，单位：分钟。
  --event_smn_topics.[N].smn_config_name
    optional    string    body    机器人名称。
  --event_smn_topics.[N].urn
    optional    string    body    smn urn，可以在SMN服务查看对应主题的urn。
  --period.[N].period_num
    optional    integer    body    周期，取值为1到24。
  --period.[N].period_time
    optional    string    body    小时:分钟，样例：00:59
  --smn_topics.[N].duty_schedule_name
    optional    string    body    值班表名称。
  --smn_topics.[N].max_send_times
    optional    integer    body    最大告警次数，取值为 [1, 50]。
  --smn_topics.[N].name
    optional    string    body    主题名称。
  --smn_topics.[N].notify_method
    optional    string    body    告警方式：主题、责任人、值班表和钉钉机器人，取值如下：
    - SUBJECT: 主题
    - OWNER： 责任人
    - DUTY_SCHEDULE: 值班表
    - DINGDING: 钉钉机器人
  --smn_topics.[N].other_persons
    optional    string    body    抄送人，示例：["lin","hua"]。
  --smn_topics.[N].protocol
    optional    string    body    告警协议：短信、邮件、电话，示例：["email"] "email"：邮件传输协议,"sms"：短信传输协议,"callnotify":语音, "dingding":个人钉钉。
  --smn_topics.[N].send_interval
    optional    integer    body    告警间隔，取值为[5, 60]，单位：分钟。
  --smn_topics.[N].smn_config_name
    optional    string    body    机器人名称。
  --smn_topics.[N].urn
    optional    string    body    smn urn，可以在SMN服务查看对应主题的urn。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio CreateFactoryBaseline --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio CreateFactoryBaseline --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "alarm_enable": true,
    "baseline_alarm_enable": true,
    "buffer": 3600000,
    "enable": true,
    "event_alarm": [
      {}
    ],
    "event_smn_topics": [
      {
        "duty_schedule_name": "444",
        "max_send_times": 1,
        "name": "null",
        "notify_method": "DUTY_SCHEDULE",
        "other_persons": "null",
        "protocol": "[\"sms\",\"email\",\"callnotify\"]",
        "send_interval": 60,
        "smn_config_name": "null",
        "urn": "null"
      }
    ],
    "name": "3333334454",
    "owner_name": "zhuangzhaodian",
    "period": [
      {
        "period_num": 0,
        "period_time": "string"
      }
    ],
    "priority": 3,
    "sign_enable": false,
    "sla_hour": "00",
    "sla_min": "00",
    "sla_task_ids": [
      {}
    ],
    "smn_topics": [
      {
        "duty_schedule_name": "444",
        "max_send_times": 1,
        "name": "null",
        "notify_method": "DUTY_SCHEDULE",
        "other_persons": "null",
        "protocol": "[\"sms\",\"email\",\"callnotify\"]",
        "send_interval": 60,
        "smn_config_name": "null",
        "urn": "null"
      }
    ],
    "type": "DAY",
    "workspace_id": "62fbba734e634c5087656fc3ff7adf34"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio CreateFactoryBaseline --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLF.21203",
  "error_msg": "The value of parameter [owner_name] does not exist, please check again its value."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
