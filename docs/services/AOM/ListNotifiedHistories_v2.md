# ListNotifiedHistories

获取告警发送结果。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/alarm-notified-histories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --event_sn
    optional    string    query    告警流水号
```

## 请求示例

```bash
hcloud AOM ListNotifiedHistories/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  notified_histories.[N].event_sn
    string    告警流水号
  notified_histories.[N].notifications.[N].action_rule
    string    告警行动规则名称
  notified_histories.[N].notifications.[N].notifier_channel
    string    通知类型。SMN：消息通知服务
  notified_histories.[N].notifications.[N].smn_channel.sent_time
    integer    发送时间。
  notified_histories.[N].notifications.[N].smn_channel.smn_notified_history.[N].smn_notified_content
    string    smn发送消息的内容
  notified_histories.[N].notifications.[N].smn_channel.smn_notified_history.[N].smn_subscription_status
    integer    smn的订阅的状态
  notified_histories.[N].notifications.[N].smn_channel.smn_notified_history.[N].smn_subscription_type
    string    smn的订阅类型
  notified_histories.[N].notifications.[N].smn_channel.smn_request_id
    string    请求smn服务的请求id。
  notified_histories.[N].notifications.[N].smn_channel.smn_response_body
    string    调用smn服务返回的信息。
  notified_histories.[N].notifications.[N].smn_channel.smn_response_code
    string    调用smn服务返回的http状态码。
  notified_histories.[N].notifications.[N].smn_channel.smn_topic
    string    smn的主题。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "notified_histories": [
    {
      "event_sn": "1044686593798963201",
      "notifications": [
        {
          "action_rule": "lhy_alarm_action_test01",
          "notifier_channel": "SMN",
          "smn_channel": {
            "sent_time": 1669114269797,
            "smn_notified_history": [
              {
                "smn_notified_content": "\u003cstyle\u003e\n    span {\n        display: inline-block;\n        float: left;\n        font-size: 14px;\n    }\n\n    b {\n        display: inline-block;\n        float: left;\n        color: #252B3A;\n        font-size: 14px\n    }\n\u003c/style\u003e\n\u003ctable border=\"0\" cellpadding=\"0\" cellspacing=\"0\"\n       style=\"font-family:Helvetica,Arial,PingFangSC-Regular,Hiragino Sans GB,Microsoft YaHei,微软雅黑,Microsoft JhengHei;border-spacing:0px 14px;font-size:14px;padding-left: 30px;line-height:25px;\"\u003e\n    \u003cthead\u003e\n    \u003ctr style=\"font-size:14px;\"\u003e\n        \u003ctd colspan=\"2\" style=\"line-height:28px;color:#6e6e6e;font-size:14px\"\u003e\n            \u003cb\u003e尊敬的\u0026nbsp;\u003c/b\u003e\n            \u003cb\u003e用户\u003c/b\u003e\n            \u003cb\u003e\u0026nbsp;，您好！\u003c/b\u003e\n        \u003c/td\u003e\n    \u003c/tr\u003e\n    \u003c/thead\u003e\n    \u003ctr\u003e\n        \u003ctd colspan=\"2\"\u003e\n            \u003cspan\u003e您在\u0026nbsp;\u003c/span\u003e\n            \u003cb\u003e{region_name}\u003c/b\u003e\n            \u003cspan\u003e\u0026nbsp;区域设置的告警行动规则\u003c/span\u003e\n            \u003cb\u003e\u0026nbsp;lhy_alarm_action_test01\u0026nbsp;\u003c/b\u003e\n            \u003cspan\u003e新增\u003c/span\u003e\n            \u003cspan\u003e\u0026nbsp;1\u0026nbsp;条运维通知\u003c/span\u003e\n\n\n            \u003cspan\u003e\u003cspan\u003e，阈值规则为\u0026nbsp;\u003c/span\u003e\u003cb\u003elhy_test_001\u003c/b\u003e\u003c/span\u003e\n            \u003cspan\u003e。更多信息请登录AOM。\u003c/span\u003e\n            \u003cbr\u003e\n            \u003cbr\u003e\n        \u003c/td\u003e\n    \u003c/tr\u003e\n\n    \u003ctr style=\"font-size:14px;\"\u003e\n        \u003ctd colspan=\"2\"\u003e\n            \u003cp style=\"margin-bottom: -20px; margin-top: -26px;\"\u003e\n                \u003cspan style=\"color:#252B3A;line-height:24px\"\u003e详细信息如下，请您查阅：\u003c/span\u003e\n            \u003c/p\u003e\n        \u003c/td\u003e\n    \u003c/tr\u003e\n    \u003ctd\u003e\u003cdiv\u003e账号：kaifatest;\u003cbr\u003e\n通知类型：告警;\u003cbr\u003e\nCAS应用名称: app-1;\u003cbr\u003e\n告警类型：NA;\u003cbr\u003e\n事件级别：紧急;\u003cbr\u003e\n事件名称：lhy_test_001;\u003cbr\u003e\n发生时间：2022-11-22 18:51:05 GMT+08:00;\u003cbr\u003e\n事件源：AOM;\u003cbr\u003e\n资源类型：Application;\u003cbr\u003e\n资源标识：\u003cbr\u003e\u0026nbsp;\u0026nbsp;casApplicationID:2d216a2b-9a58-452e-9a82-fc0c7cbcd322;\u003cbr\u003e\u0026nbsp;\u0026nbsp;casApplicationName:app-1;\u003cbr\u003e\n可能原因：当创建的阈值规则的指标数据达到阈值条件时且告警级别为”紧急”，产生此告警。;\u003cbr\u003e\n详情：https://console.xxx/aom/alarmlist;\u003cbr\u003e\n附加信息：阈值规则 lhy_test_001 状态从 “数据不足” 变为 “超限阈值” 。状态变化详细信息：指标名称为“cpuCoreLimit”，最新指标数据取值“0.250”，满足阈值条件“\u0026gt;=0”。;\u003cbr\u003e\n修复建议：NA;\u003cbr\u003e\u003cdiv/\u003e\u003c/td\u003e\n  \u003c/table\u003e",
                "smn_subscription_status": 1,
                "smn_subscription_type": "email"
              },
              {
                "smn_notified_content": "【AOM】发生紧急_告警_新增\n告警名称：lhy_test_001;\nCAS应用名称: app-1;\n发生时间：2022-11-22 18:51:05 GMT+08:00;\n详情：https://console.xxx/aom/alarmlist;\n告警内容：阈值规则 lhy_test_001 状态从 “数据不足” 变为 “超限阈值” 。状态变化详细信息：指标名称为“cpuCoreLimit”，最新指标数据取值“0.250”，满足阈值条件“\u003e=0”。;\n本消息是由kaifatest在AOM告警规则中配置;更多信息请登录AOM。",
                "smn_subscription_status": 0,
                "smn_subscription_type": "sms"
              },
              {
                "smn_notified_content": "【AOM】发生紧急_告警_新增\n告警名称：lhy_test_001;\nCAS应用名称: app-1;\n发生时间：2022-11-22 18:51:05 GMT+08:00;\n详情：https://console.xxx/aom/alarmlist;\n告警内容：阈值规则 lhy_test_001 状态从 “数据不足” 变为 “超限阈值” 。状态变化详细信息：指标名称为“cpuCoreLimit”，最新指标数据取值“0.250”，满足阈值条件“\u003e=0”。;\n本消息是由kaifatest在AOM告警规则中配置;更多信息请登录AOM。",
                "smn_subscription_status": 0,
                "smn_subscription_type": "sms"
              }
            ],
            "smn_request_id": "600bfa7447da48068312bba0fb2b3afa",
            "smn_response_body": "{\"message_id\":\"b5db3a3419b84cc29d438a7dba336c20\",\"request_id\":\"600bfa7447da48068312bba0fb2b3afa\"}",
            "smn_response_code": "200",
            "smn_topic": "lhy_test01"
          }
        }
      ]
    }
  ]
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AOM.0403",
  "error_msg": "auth failed.",
  "error_type": "AUTH_FAILED",
  "trace_id": null
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AOM.0403",
  "error_msg": "auth failed.",
  "error_type": "AUTH_FAILED",
  "trace_id": null
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APM.00000500",
  "error_msg": "Internal Server Error",
  "trace_id": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
