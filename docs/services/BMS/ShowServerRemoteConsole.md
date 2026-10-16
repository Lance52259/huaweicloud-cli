# ShowServerRemoteConsole

获取裸金属服务器远程登录地址

- 云服务：BMS（BMS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/baremetalservers/{{server_id}}/remote_console`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    -
  --remote_console.protocol
    required    string    body    远程登录的协议。
  --remote_console.type
    required    string    body    远程登录的类型。
```

## 请求示例

```bash
hcloud BMS ShowServerRemoteConsole --cli-profile=profileName --project_id=value --server_id=value --remote_console.protocol=value --remote_console.type=value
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
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
