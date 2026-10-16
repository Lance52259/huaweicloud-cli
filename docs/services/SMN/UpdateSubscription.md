# UpdateSubscription

更新订阅者备注。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/notifications/topics/{{topic_urn}}/subscriptions/{{subscription_urn}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --subscription_urn
    required    string    path    订阅者的唯一的资源标识，可通过[查询订阅者列表](ListSubscriptions.xml)获取该标识。
  --topic_urn
    required    string    path    Topic的唯一的资源标识。可以通过[查看主题列表](smn_api_51004.xml)获取该标识。
  --remark
    optional    string    body    订阅者备注。订阅者备注的最大长度为128byte。
  --verification_code
    optional    string    body    订阅终端收到的验证码。
```

## 请求示例

1. 执行 `hcloud SMN UpdateSubscription --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMN UpdateSubscription --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "remark": "value",
    "verification_code": "value"
  },
  "path": {
    "project_id": "value",
    "subscription_urn": "value",
    "topic_urn": "value"
  }
}
```

```bash
hcloud SMN UpdateSubscription --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  subscription_urn
    string    订阅者的唯一资源标识。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "fdbabe38ead6482b8574f82a3d1168e9",
  "subscription_urn": "urn:smn:regionId:762bdb3251034f268af0e395c53ea09b:test_topic_v1:2e778e84408e44058e6cbc6d3c377837"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
