# ListNotifiedHistories

This API is used to obtain the alarm sending result.

- Service: AOM (AOM)
- API Version: v2
- Request: `GET /v2/{{project_id}}/alarm-notified-histories`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --event_sn
    optional    string    query    Alarm serial number.
```

## Examples

```bash
hcloud AOM ListNotifiedHistories/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  notified_histories.[N].event_sn
    string    Alarm serial number.
  notified_histories.[N].notifications.[N].action_rule
    string    Alarm action rule name.
  notified_histories.[N].notifications.[N].notifier_channel
    string    Notification type. SMN: Simple Message Notification.
  notified_histories.[N].notifications.[N].smn_channel.sent_time
    integer    Sending time.
  notified_histories.[N].notifications.[N].smn_channel.smn_notified_history.[N].smn_notified_content
    string    SMN message content.
  notified_histories.[N].notifications.[N].smn_channel.smn_notified_history.[N].smn_subscription_status
    integer    SMN subscription status.
  notified_histories.[N].notifications.[N].smn_channel.smn_notified_history.[N].smn_subscription_type
    string    SMN subscription type.
  notified_histories.[N].notifications.[N].smn_channel.smn_request_id
    string    ID for requesting SMN.
  notified_histories.[N].notifications.[N].smn_channel.smn_response_body
    string    Information returned after the SMN service is invoked.
  notified_histories.[N].notifications.[N].smn_channel.smn_response_code
    string    HTTP status code returned after the SMN service is invoked.
  notified_histories.[N].notifications.[N].smn_channel.smn_topic
    string    SMN topic.
```

## Output Examples

### Successful response example (HTTP 200)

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
                "smn_notified_content": "\u003cstyle\u003e    span {        display: inline-block;        float: left;        font-size: 14px;    }    b {        display: inline-block;        float: left;        color: #252B3A;        font-size: 14px    }\u003c/style\u003e\u003ctable border=\"0\" cellpadding=\"0\" cellspacing=\"0\"       style=\"font-family:HuaweiFont,Helvetica,Arial,PingFangSC-Regular,Hiragino Sans GB,Microsoft YaHei,Microsoft JhengHei;border-spacing:0px 14px;font-size:14px;padding-left: 30px;line-height:25px;\"\u003e    \u003cthead\u003e    \u003ctr style=\"font-size:14px;\"\u003e        \u003ctd colspan=\"2\" style=\"line-height:28px;color:#6e6e6e;font-size:14px\"\u003e            \u003cb\u003eDear\u0026nbsp;\u003c/b\u003e            \u003cb\u003eusers\u003c/b\u003e            \u003cb\u003e\u0026nbsp;\u003c/b\u003e        \u003c/td\u003e    \u003c/tr\u003e    \u003c/thead\u003e    \u003ctr\u003e        \u003ctd colspan=\"2\"\u003e            \u003cspan\u003e1 notification has been\u0026nbsp;\u003c/span\u003e            \u003cb\u003egenerated\u003c/b\u003e            \u003cspan\u003e\u0026nbsp;in region ***\u003c/span\u003e            \u003cb\u003e\u0026nbsp;based on action rule lhy_alarm_action_test01.\u003c/b\u003e            \u003cspan\u003e\u003c/span\u003e            \u003cspan\u003e\u003c/span\u003e                                    \u003cspan\u003e\u003cspan\u003eThe alarm rule is\u0026nbsp;\u003c/span\u003e\u003cb\u003elhy_test_001\u003c/b\u003e\u003c/span\u003e            \u003cspan\u003e. For more information, go to the AOM console.\u003c/span\u003e            \u003cbr\u003e            \u003cbr\u003e        \u003c/td\u003e    \u003c/tr\u003e    \u003ctr style=\"font-size:14px;\"\u003e        \u003ctd colspan=\"2\"\u003e            \u003cp style=\"margin-bottom: -20px; margin-top: -26px;\"\u003e                \u003cspan style=\"color:#252B3A;line-height:24px\"\u003eHere are the details.\u003c/span\u003e            \u003c/p\u003e        \u003c/td\u003e    \u003c/tr\u003e    \u003ctd\u003e\u003cdiv\u003eAccount: kaifatest;\u003cbr\u003eNotification Type: alarm;\u003cbr\u003eCAS Application Name: app-1;\u003cbr\u003eNotification Type: NA;\u003cbr\u003eSeverity: Critical;\u003cbr\u003eName: lhy_test_001;\u003cbr\u003eOccurred: 2022-11-22 18:51:05 GMT+08:00;\u003cbr\u003eSource: AOM;\u003cbr\u003eResource Type: Application;\u003cbr\u003eResource Identifier: \u003cbr\u003e\u0026nbsp;\u0026nbsp;casApplicationID: 2d216a2b-9a58-452e-9a82-fc0c7cbcd322;\u003cbr\u003e\u0026nbsp;\u0026nbsp;casApplicationName: app-1;\u003cbr\u003ePossible Cause: If the specified metric value crosses the threshold and the alarm severity is \\\"critical\\\", an alarm is triggered.;\u003cbr\u003eLink: https://console.xxx/aom/alarmlist;\u003cbr\u003eAdditional Info: The threshold rule lhy_test_001 status changes from \\\"init\\\" to \\\"alarm\\\". The value of \\\"cpuCoreLimit\\\" is \\\"0.250\\\" and meets the threshold criterion \\\"\u0026gt;=0\\\"\u003cbr\u003eSuggestion: NA;\u003cbr\u003e\u003cdiv/\u003e\u003c/td\u003e  \u003c/table\u003e",
                "smn_subscription_status": 1,
                "smn_subscription_type": "email"
              },
              {
                "smn_notified_content": "[AOM][Critical_alarm_generated] \nAlert Name: lhy_test_001;\nCAS Application Name: app-1;\nOccurrence Time: 2022-11-22 18:51:05 GMT+08:00;\nLink: https://console.xxx/aom/alarmlist;\nAlert Content: The threshold rule lhy_test_001 status changes from \"init\" to \"alarm\". The value of \"cpuCoreLimit\" is \"0.250\" and meets the threshold criterion \"\u003e=0\".;\nThis message is configured in an AOM alarm rule by kaifatest. For more information, go to the AOM console.\",",
                "smn_subscription_status": 0,
                "smn_subscription_type": "sms"
              },
              {
                "smn_notified_content": "[AOM][Critical_alarm_generated] \nAlert Name: lhy_test_001;\nCAS Application Name: app-1;\nOccurrence Time: 2022-11-22 18:51:05 GMT+08:00;\nLink: https://console.xxx/aom/alarmlist;\nAlert Content: The threshold rule lhy_test_001 status changes from \"init\" to \"alarm\". The value of \"cpuCoreLimit\" is \"0.250\" and meets the threshold criterion \"\u003e=0\".;\nThis message is configured in an AOM alarm rule by kaifatest. For more information, go to the AOM console.\",",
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
### Error response example (HTTP 401)

```json
{
  "error_code": "AOM.0403",
  "error_msg": "auth failed.",
  "error_type": "AUTH_FAILED",
  "trace_id": null
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "AOM.0403",
  "error_msg": "auth failed.",
  "error_type": "AUTH_FAILED",
  "trace_id": null
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APM.00000500",
  "error_msg": "Internal Server Error",
  "trace_id": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
