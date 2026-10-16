# ListNotifySmnTopicConfig

查询消息订阅功能板块, SMN主题的订阅事件的启用状态和订阅消息的启用状态。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/notification`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project_Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息, 与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
```

## 请求示例

```bash
hcloud MPC ListNotifySmnTopicConfig --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  notifications.[N].event_name
    string    消息事件的名称.
  notifications.[N].status
    string    事件通知模板选中状态
  notifications.[N].topic
    string    事件通知主题的URN.
  notifications.[N].msg_type
    integer    订阅消息类型.
  total
    integer    事件通知模板总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "notifications": [
    {
      "event_name": "RemuxComplete",
      "msg_type": 3,
      "status": "on",
      "topic": "urn: smn:cn-north-4:tenantId:topic"
    },
    {
      "event_name": "AnimatedGraphicsComplete",
      "msg_type": 3,
      "status": "on",
      "topic": "urn: smn:cn-north-4:tenantId:topic"
    },
    {
      "event_name": "TranscodeComplete",
      "msg_type": 3,
      "status": "on",
      "topic": "urn: smn:cn-north-4:tenantId:topic"
    },
    {
      "event_name": "ThumbnailComplete",
      "msg_type": 3,
      "status": "off",
      "topic": "urn: smn:cn-north-4:tenantId:topic"
    },
    {
      "event_name": "TranscodeStart",
      "msg_type": 3,
      "status": "on",
      "topic": "urn: smn:cn-north-4:tenantId:topic"
    },
    {
      "event_name": "ParseComplete",
      "msg_type": 3,
      "status": "on",
      "topic": "urn: smn:cn-north-4:tenantId:topic"
    },
    {
      "event_name": "EditingComplete",
      "msg_type": 3,
      "status": "on",
      "topic": "urn: smn:cn-north-4:tenantId:topic"
    }
  ],
  "total": 7
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MPC.10208",
  "error_msg": "Failed to verify the tenant ID."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
