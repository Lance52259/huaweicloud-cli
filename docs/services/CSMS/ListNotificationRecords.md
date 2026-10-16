# ListNotificationRecords

查询三个月内所有已触发的事件通知记录。

- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/csms/notification-records`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud CSMS ListNotificationRecords --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  records.[N].event_name
    string    凭据名称。
  records.[N].trigger_event_type
    string    事件类型。
    - SECRET_VERSION_CREATED:版本创建
    - SECRET_VERSION_EXPIRED:版本过期
    - SECRET_ROTATED:凭据轮转成功
    - SECRET_DELETED:凭据删除
    - SECRET_ROTATED_FAILED:凭据轮转失败
  records.[N].create_time
    integer    事件通知记录的创建时间，时间戳，即从1970年1月1日至该时间的总秒数。
  records.[N].secret_name
    string    凭据名称。
  records.[N].secret_type
    string    凭据类型
    
    - COMMON：通用凭据(默认)。用于应用系统中的各种敏感信息储存。
    - RDS：RDS凭据 。专门针对RDS的凭据，用于存储RDS的账号信息。（已不支持，使用RDS-FG替代）
    - RDS-FG：RDS凭据 。专门针对RDS的凭据，用于存储RDS的账号信息。
    - GaussDB-FG：TaurusDB凭据。专门针对TaurusDB的凭据，用于存储TaurusDB的账号信息。
  records.[N].notification_target_name
    string    事件通知的对象名称。
  records.[N].notification_target_id
    string    事件通知的对象ID。
  records.[N].notification_content
    string    事件通知的内容。
  records.[N].notification_status
    string    事件通知状态。
    
    - SUCCESS：事件通知成功。
    - FAIL：事件通知失败。
    - INVALID：事件通知配置主题信息无效或不正确，无法触发通知。
  page_info.next_marker
    string    下一页查询地址（本页的末尾凭据名称，下一页起始凭据名称）。
  page_info.previous_marker
    string    本页的起始凭据名称，上一页末尾凭据名称。
  page_info.current_count
    integer    本页返回条目数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "records": [
    {
      "create_time": 1581507580000,
      "event_name": "demo-event",
      "notification_content": "{\"eventName\":\"TestEvent20221112\",\"eventType\":\"SECRET_VERSION_EXPIRED\",\"eventTime\":\"2023-04-14T20:25:10.126Z\",\"data\":{\"secretId\":\"fde3d6ba-cb31-40b0-b6c4-78757050f8c8\",\"secretName\":\"Secret20230325\",\"createTime\":\"2023-03-22T20:43:04.000Z\",\"updateTime\":\"2023-04-14T20:18:29.000Z\",\"versionId\":\"v18\",\"versionExpireTime\":\"2023-03-29T17:07:23.000Z\"}}",
      "notification_status": "SUCCESS",
      "notification_target_id": "urn:smn:cn-north-4:SecertExpirationTest",
      "notification_target_name": "SecertExpirationNotificationTest",
      "secret_name": "demo-secret",
      "secret_type": "COMMON",
      "trigger_event_type": "SECRET_VERSION_EXPIRED"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 502）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 504）

```json
{
  "error": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
