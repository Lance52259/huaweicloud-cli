# AddSubscriptionFromSubscriptionUser

为指定的Topic添加订阅者，订阅者信息来源为订阅用户列表。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/notifications/topics/{{topic_urn}}/subscriptions/from-subscription-users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --topic_urn
    required    string    path    Topic的唯一的资源标识，可通过[查询主题列表](smn_api_51004.xml)获取该标识。
  --ids.[N]
    required    array<string>    body    订阅用户ID列表。
```

## 请求示例

1. 执行 `hcloud SMN AddSubscriptionFromSubscriptionUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMN AddSubscriptionFromSubscriptionUser --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "topic_urn": "value"
  }
}
```

```bash
hcloud SMN AddSubscriptionFromSubscriptionUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  subscriptions_result.[N].http_code
    integer    返回码。
  subscriptions_result.[N].request_id
    string    请求的唯一标识ID。
  subscriptions_result.[N].subscription_urn
    string    订阅者的唯一资源标识。
  subscriptions_result.[N].error_code
    string    返回信息对应的代码。
  subscriptions_result.[N].error_msg
    string    服务异常错误信息描述。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "subscriptions_result": [
    {
      "http_code": 201,
      "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085",
      "subscription_urn": "urn:smn:regionId:762bdb3251034f268af0e395c53ea09b:test_topic_v1:2e778e84408e44058e6cbc6d3c377837"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
