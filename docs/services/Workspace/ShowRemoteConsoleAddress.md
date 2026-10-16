# ShowRemoteConsoleAddress

用于直接获取远程登录控制台地址。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/desktops/{{desktop_id}}/remote-consoles`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_id
    required    string    path    桌面ID。
```

## 请求示例

```bash
hcloud Workspace ShowRemoteConsoleAddress --cli-profile=profileName --project_id=value --desktop_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  type
    string    登录类型。
  url
    string    远程登录控制台地址。
  protocol
    string    登录协议。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "type": "novnc",
  "url": "https://console.xxx.huawei.com/vnc/xxx/vnc_auto.html?token=803xxxx-704b-4xxx-bbb8-82907cxxx77\u0026lang=EN"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
