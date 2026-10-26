# DeleteDesktop

删除单个桌面，删除后无法恢复。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/desktops/{{desktop_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_id
    required    string    path    桌面ID。
  --delete_users
    optional    boolean    query    删除桌面后，如果当前用户没有其它桌面，可以删除桌面用户。true：删除用户，false：不删除用户，默认为false。
  --email_notification
    optional    boolean    query    删除桌面后，是否给桌面用户发送系统通知邮件。true：发送，false：不发送。默认为true。
  --is_force_delete
    optional    boolean    query    是否强制删除。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace DeleteDesktop --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace DeleteDesktop --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "desktop_id": "value",
    "project_id": "value"
  },
  "query": {
    "delete_users": true,
    "email_notification": true,
    "is_force_delete": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace DeleteDesktop --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
