# NovaShowRemoteConsole

获取弹性云服务器VNC远程登录地址。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v2.1/{{project_id}}/servers/{{server_id}}/remote-consoles`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --OpenStack-API-Version
    optional    string    header    微版本头
  --server_id
    required    string    path    云服务器ID。
  --remote_console.protocol
    required    string    body    远程登录协议，请将protocol配置为“vnc”
  --remote_console.type
    required    string    body    远程登录的类型，请将type配置为“novnc”
```

## 请求示例

1. 执行 `hcloud ECS NovaShowRemoteConsole --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS NovaShowRemoteConsole --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "remote_console": {
      "protocol": "value",
      "type": "value"
    }
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

```bash
hcloud ECS NovaShowRemoteConsole --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  remote_console.url
    string    远程登录的url。
    
    该url有效时间10min，超过10min请重新获取。
  remote_console.type
    string    远程登录的类型。
  remote_console.protocol
    string    远程登录的协议。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "remote_console": {
    "protocol": "vnc",
    "type": "novnc",
    "url": "https://nova-novncproxy.az21.dc1.domainname.com:8002/vnc.auto.html?token=80fa7c8d-37fe-451e-8b08-bfbd9fb6a4df\u0026lang=EN"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
