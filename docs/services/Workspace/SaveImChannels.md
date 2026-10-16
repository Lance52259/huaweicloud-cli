# SaveImChannels

配置 IM 通道（钉钉/企业微信/飞书/wework）。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/ai-agents/im-channels`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    required    string    body    Agent 实例主键 ID
  --im_channels.[N].platform
    required    string    body    IM 平台类型：wecom / feishu / dingtalk-connector
  --im_channels.[N].client_id
    optional    string    body    客户端 ID
  --im_channels.[N].client_secret
    optional    string    body    客户端密钥
  --im_channels.[N].enabled
    optional    boolean    body    是否启用
  --im_channels.[N].platform_specific.{*}
    optional    string    body    平台扩展配置
```

## 请求示例

1. 执行 `hcloud Workspace SaveImChannels --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace SaveImChannels --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "id": "value",
    "im_channels": [
      {
        "client_id": "value",
        "client_secret": "value",
        "enabled": true,
        "platform": "value",
        "platform_specific": {
          "{*}": "value"
        }
      }
    ]
  }
}
```

```bash
hcloud Workspace SaveImChannels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  config_ids.[N]
    array<string>    配置 ID 列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "config_ids": [
    "1001",
    "1002"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
