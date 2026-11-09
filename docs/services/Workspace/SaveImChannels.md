# SaveImChannels

配置 IM 通道（钉钉/企业微信/飞书/wework）。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/ai-agents/im-channels`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace SaveImChannels --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace SaveImChannels --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "id": "1234567890",
    "im_channels": [
      {
        "client_id": "cli_xxxxx",
        "client_secret": "my_secret_key",
        "enabled": true,
        "platform": "feishu",
        "platform_specific": {
          "{*}": "value"
        }
      }
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace SaveImChannels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
