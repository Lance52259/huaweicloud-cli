# DeleteDesktop

删除单个桌面，删除后无法恢复。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/desktops/{{desktop_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud Workspace DeleteDesktop --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace DeleteDesktop --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud Workspace DeleteDesktop --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
