# UpdateDesktop

修改桌面属性。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/desktops/{{desktop_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_id
    required    string    path    桌面ID。
  --desktop.computer_name
    optional    string    body    桌面名。
  --desktop.self_backup_management
    optional    string    body    是否开启快照的操作类型,"0":关闭 "1":开启。
```

## 请求示例

```bash
hcloud Workspace UpdateDesktop --cli-profile=profileName --project_id=value --desktop_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    错误码。
  error_msg
    string    错误描述。
  error_detail
    string    错误详情。
  encoded_authorization_message
    string    加密后的详细拒绝原因，用户可以自行调用STS服务的decode-authorization-message接口进行解密。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
