# NovaShowVncConsole

获取弹性云服务器VNC远程登录地址。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST 15 /v2.1/{{project_id}}/servers/{{server_id}}/action`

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
  --os-getVNCConsole.type
    required    string    body    获取对象，请将type配置为“novnc”。
```

## 请求示例

```bash
hcloud ECS NovaShowVncConsole --cli-profile=profileName --project_id=value --server_id=value --os-getVNCConsole.type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  console.url
    string    远程登录的url。
    
    该url有效时间10min，超过10min请重新获取。
  console.type
    string    远程登录的类型。
  console.protocol
    string    远程登录的协议。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "console": {
    "type": "novnc",
    "url": "https://nova-novncproxy.az21.dc1.domainname.com:8002/vnc.auto.html?token=80fa7c8d-37fe-451e-8b08-bfbd9fb6a4df\u0026lang=EN"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
