# ListNotificationSettings

获取消息通知配置列表。

- 云服务：IAMAccessAnalyzer（IAMAccessAnalyzer）
- 接口版本：v1
- 请求方式：`GET /v5/notification-settings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
