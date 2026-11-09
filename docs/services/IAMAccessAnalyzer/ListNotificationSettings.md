# ListNotificationSettings

获取消息通知配置列表。

- 云服务：IAMAccessAnalyzer（IAMAccessAnalyzer）
- 接口版本：v1
- 请求方式：`GET /v5/notification-settings`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --limit
    optional    integer    query    单页最大结果数。
  --marker
    optional    string    query    页面标记。
```

## 请求示例

```bash
hcloud IAMAccessAnalyzer ListNotificationSettings --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  notification_settings.[N].id
    string    消息通知配置的唯一标识符。
  notification_settings.[N].urn
    string    消息通知配置的唯一资源标识符。
  notification_settings.[N].analyzer_id
    string    分析器的唯一标识符。
  notification_settings.[N].analyzer_name
    string    分析器的名称。
  notification_settings.[N].analyzer_type
    string    分析器的类型。
    - account: 账号级外部访问分析器
    - organization：组织级外部访问分析器
    - account_unused_access：账号级未使用访问分析器
    - organization_unused_access：组织级未使用访问分析器
    - account_privilege_escalation：账号级提权访问分析器
    - account_iam_best_practice：账号级IAM最佳实践分析器
  notification_settings.[N].mc_switch
    boolean    是否开启消息中心通知开关。
  notification_settings.[N].smn_topic_urns.[N]
    array<string>    消息通知配置的SMN主题URN列表。
  notification_settings.[N].created_at
    string    创建消息通知配置的时间。
  notification_settings.[N].updated_at
    string    上次更新消息通知配置的时间。
  page_info.current_count
    integer    当前页中的项数。
  page_info.next_marker
    string    如果存在更多可用的输出，那么该值表示可用输出比当前响应中包含的更多。在后续调用此操作时，您可以在标记请求参数中使用此值，以获取输出的下一部分。您应该重复这个过程，直到next_marker返回为null。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "notification_settings": [
    {
      "analyzer_id": "3de500b3f6c74b0a8ef170656f8a6376",
      "analyzer_name": "external_analyzer_1",
      "analyzer_type": "account",
      "created_at": "2023-09-07T08:04:41.698Z",
      "id": "{notification_setting_id}",
      "mc_switch": true,
      "smn_topic_urns": [
        "urn:smn:cn-north-7:******:test1"
      ],
      "updated_at": "2023-09-07T08:04:41.698Z",
      "urn": "AccessAnalyzer:{region_id}:{domain_id}:notificationSetting:{notification_setting_id}"
    },
    {
      "analyzer_id": "7d866d909fda4e32b1fc2aae45c34a97",
      "analyzer_name": "external_analyzer_2",
      "analyzer_type": "account",
      "created_at": "2023-09-07T08:04:41.698Z",
      "id": "{notification_setting_id}",
      "mc_switch": true,
      "smn_topic_urns": [
        "urn:smn:cn-north-7:******:test1"
      ],
      "updated_at": "2023-09-07T08:04:41.698Z",
      "urn": "AccessAnalyzer:{region_id}:{domain_id}:notificationSetting:{notification_setting_id}"
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": null
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
