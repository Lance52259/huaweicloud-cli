# BatchDeleteSubscriptionsByTopic

批量删除指定主题的订阅，每个订阅终端的删除结果在响应体中依次展示。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/notifications/topics/{{topic_urn}}/subscriptions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --topic_urn
    required    string    path    Topic的唯一的资源标识，可通过[查询主题列表](smn_api_51004.xml)获取该标识。
  --subscription_urns.[N].subscription_urn
    required    string    body    订阅者的唯一的资源标识。
```

## 请求示例

```bash
hcloud SMN BatchDeleteSubscriptionsByTopic --cli-profile=profileName --project_id=value --topic_urn=value --subscription_urns.[N].subscription_urn=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  subscriptions_result.[N].request_id
    string    请求的唯一标识ID。
  subscriptions_result.[N].http_code
    integer    返回码。
  subscriptions_result.[N].code
    string    服务异常错误信息编码。
  subscriptions_result.[N].message
    string    服务异常错误信息描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "subscriptions_result": [
    {
      "http_code": 200,
      "request_id": "0751f55b56ca4138a09737884a1fbeac"
    },
    {
      "http_code": 200,
      "request_id": "0751f55b56ca4138a09737884a1fbeac"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
