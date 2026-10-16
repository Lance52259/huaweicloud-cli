# UpdateCloudUserFolderAssignment

修改个人文件夹。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`PATCH /v1/{{project_id}}/cloud-storages/{{storage_id}}/actions/update-folder/{{cloud_assignment_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cloud_assignment_id
    required    string    path    文件夹id。
  --storage_id
    required    string    path    WKS存储ID。
  --update_user_assignment_info.action_get
    optional    boolean    body    云存储于本地设备的权限，下载：
    true : 允许下载。
    false: 不允许下载。
  --update_user_assignment_info.action_put
    optional    boolean    body    云存储于本地设备的权限，上传：
    true : 允许上传。
    false: 不允许上传。
  --update_user_assignment_info.file_system_quota
    optional    integer    body    配额。
  --update_user_assignment_info.roam_action_get
    optional    boolean    body    云存储于云桌面/云应用权限，下载：
    true : 允许下载。
    false: 不允许下载。
  --update_user_assignment_info.roam_action_put
    optional    boolean    body    云存储于云桌面/云应用权限，上传：
    true : 允许上传。
    false: 不允许上传。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp UpdateCloudUserFolderAssignment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp UpdateCloudUserFolderAssignment --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "update_user_assignment_info": {
      "action_get": true,
      "action_put": true,
      "file_system_quota": 1,
      "roam_action_get": true,
      "roam_action_put": true
    }
  },
  "path": {
    "cloud_assignment_id": "value",
    "project_id": "value",
    "storage_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp UpdateCloudUserFolderAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
