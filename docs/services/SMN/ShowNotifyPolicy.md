# ShowNotifyPolicy

查询通知策略

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/notifications/topics/{{topic_urn}}/notify-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --topic_urn
    required    string    path    Topic的唯一的资源标识，可通过[查询主题列表](smn_api_51004.xml)获取该标识。
```

## 请求示例

```bash
hcloud SMN ShowNotifyPolicy --cli-profile=profileName --project_id=value --topic_urn=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID。
  id
    string    通知策略ID。
  protocol
    string    通知策略类型，当前仅支持语音。
  polling.[N].order
    integer    当前轮询的序号。
  polling.[N].subscriptions.[N].subscription_urn
    string    当前轮询的序号。
  polling.[N].subscriptions.[N].endpoint
    string    订阅终端urn列表。
  polling.[N].subscriptions.[N].remark
    string    备注。
  polling.[N].subscriptions.[N].status
    integer    订阅者状态：0表示订阅还未确认，1表示已经确认，3表示已经取消确认。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "9d1ff67d195d44c1aed4edd92cc44cd1",
  "polling": [
    {
      "order": 1,
      "subscriptions": [
        {
          "endpoint": "13612345611",
          "remark": "",
          "status": 1,
          "subscription_urn": "urn:smn:regionId:240489644ad14ace8e022869d34411a4:eee:45c05e14762c478aa2ef6b16153b521f"
        },
        {
          "endpoint": "13612345622",
          "remark": "",
          "status": 1,
          "subscription_urn": "urn:smn:regionId:240489644ad14ace8e022869d34411a4:eee:45c05e14762c478aa2ef6b16153b5222"
        }
      ]
    },
    {
      "order": 2,
      "subscriptions": [
        {
          "endpoint": "13612345633",
          "remark": "",
          "status": 1,
          "subscription_urn": "urn:smn:regionId:240489644ad14ace8e022869d34411a4:eee:45c05e14762c478aa2ef6b16153b521f"
        },
        {
          "endpoint": "13612345644",
          "remark": "",
          "status": 1,
          "subscription_urn": "urn:smn:regionId:240489644ad14ace8e022869d34411a4:eee:45c05e14762c478aa2ef6b16153b5222"
        }
      ]
    }
  ],
  "protocol": "callnotify",
  "request_id": "2f97a871015348529bccc070417ef16f"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
