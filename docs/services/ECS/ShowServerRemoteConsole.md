# ShowServerRemoteConsole

获取弹性云服务器VNC远程登录地址。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/cloudservers/{{server_id}}/remote_console`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    云服务器ID。
  --remote_console.protocol
    required    string    body    远程登录协议，请将protocol配置为“vnc”。
  --remote_console.type
    required    string    body    远程登录的类型，请将type配置为“novnc”。
```

## 请求示例

```bash
hcloud ECS ShowServerRemoteConsole --cli-profile=profileName --project_id=value --server_id=value --remote_console.protocol=value --remote_console.type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  remote_console.protocol
    string    远程登录的协议。
  remote_console.type
    string    远程登录的类型。
  remote_console.url
    string    远程登录的url。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "remote_console": {
    "protocol": "vnc",
    "type": "novnc",
    "url": "https://nova-novncproxy.az1.dc1.domainname.com:8002/vnc_auto.html?token=0fda3eca-8232-4249-a69f-44ce8ab31be6\u0026lang=EN\u0026tLength=70"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
