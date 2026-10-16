# BatchDeleteDesktops

批量删除桌面，删除后无法恢复。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktops/batch-delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_ids.[N]
    required    array<string>    body    待删除的桌面ID列表。
  --delete_users
    optional    boolean    body    删除桌面后，如果当前用户没有其它桌面，可以删除桌面用户。true：删除用户，false：不删除用户，默认为false。
  --email_notification
    optional    boolean    body    是否邮件通知，true：邮件通知，false：不通知，默认值true。
  --is_force_delete
    optional    boolean    body    是否强制删除，true：强制删除，false：不强制删除。
```

## 请求示例

1. 执行 `hcloud Workspace BatchDeleteDesktops --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace BatchDeleteDesktops --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "delete_users": true,
    "desktop_ids": [
      {}
    ],
    "email_notification": true,
    "is_force_delete": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace BatchDeleteDesktops --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "abc85365-0b2e-4b4f-a091-f7db72072d4b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
