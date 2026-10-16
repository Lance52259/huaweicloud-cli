# ChangeCluster

切换文件夹归属集群，该操作需要sfs先操作文件系统切换后调用。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cloud-storages/{{storage_id}}/actions/change-cluster`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --storage_id
    required    string    path    WKS存储ID。
  --cloud_storage_assignment_ids.[N]
    required    array<string>    body    文件系统id,
  --target_cluster_group_id
    required    string    body    目标集群ID
  --target_project_config_id
    required    string    body    目标项目配置ID
```

## 请求示例

1. 执行 `hcloud WorkspaceApp ChangeCluster --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ChangeCluster --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cloud_storage_assignment_ids": [
      {}
    ],
    "target_cluster_group_id": "value",
    "target_project_config_id": "value"
  },
  "path": {
    "project_id": "value",
    "storage_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp ChangeCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items.[N].id
    string    存储分配的唯一标识符。
  items.[N].attach_id
    string    目标用户id。
  items.[N].attach
    string    目标用户。
  items.[N].quota
    integer    配额。
  items.[N].action_put
    boolean    云存储于本地设备的权限，上传：
    true : 允许上传。
    false: 不允许上传。
  items.[N].action_get
    boolean    云存储于本地设备的权限，下载：
    true : 允许下载。
    false: 不允许下载。
  items.[N].roam_action_put
    boolean    云存储于云桌面/云应用权限，上传：
    true : 允许上传。
    false: 不允许上传。
  items.[N].roam_action_get
    boolean    云存储于云桌面/云应用权限，下载：
    true : 允许下载。
    false: 不允许下载。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
