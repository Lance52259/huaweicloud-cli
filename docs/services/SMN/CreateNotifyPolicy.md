# CreateNotifyPolicy

创建通知策略

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/notifications/topics/{{topic_urn}}/notify-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --topic_urn
    required    string    path    Topic的唯一的资源标识，可通过[查询主题列表](smn_api_51004.xml)获取该标识。
  --polling.[N].order
    required    integer    body    当前轮询的序号。
  --polling.[N].subscription_urns.[N]
    required    array<string>    body    订阅终端urn列表。
  --protocol
    required    string    body    通知策略类型，当前仅支持语音。
```

## 请求示例

1. 执行 `hcloud SMN CreateNotifyPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMN CreateNotifyPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "polling": [
      {
        "order": 1,
        "subscription_urns": [
          {}
        ]
      }
    ],
    "protocol": "value"
  },
  "path": {
    "project_id": "value",
    "topic_urn": "value"
  }
}
```

```bash
hcloud SMN CreateNotifyPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    请求的唯一标识ID
  id
    string    通知策略ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": "7824d9c2f4e94fdfabd9fcdd4da0d564",
  "request_id": "f6832d5dd17f4090b0e29c6f9a026b17"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
