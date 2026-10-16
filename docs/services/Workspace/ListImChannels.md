# ListImChannels

根据 Agent 实例主键 ID 查询其配置的 IM 通道列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v3/ai-agents/{{id}}/im-channels`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    required    string    path    Agent 实例主键 ID
```

## 请求示例

```bash
hcloud Workspace ListImChannels --cli-profile=profileName --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  im_channels.[N].platform
    string    IM 平台类型：wecom / feishu / dingtalk-connector
  im_channels.[N].enabled
    boolean    是否启用
  im_channels.[N].client_id
    string    客户端 ID
  im_channels.[N].platform_specific.{*}
    string    平台扩展配置
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "im_channels": [
    {
      "client_id": "cli_xxxxx",
      "enabled": true,
      "platform": "feishu",
      "platform_specific": {
        "app_id": "app_123"
      }
    },
    {
      "client_id": "ding_xxxxx",
      "enabled": false,
      "platform": "dingtalk-connector",
      "platform_specific": {}
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
