# ChangeCluster

切换文件夹归属集群，该操作需要sfs先操作文件系统切换后调用。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cloud-storages/{{storage_id}}/actions/change-cluster`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp ChangeCluster --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ChangeCluster --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp ChangeCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
{
  "items": [
    {
      "action_get": false,
      "action_put": false,
      "attach": "USER001***@local.com",
      "attach_id": "xxx-xxx-x-xxx",
      "id": "xxxxawsd1124901lalp1209",
      "quota": 2147483647,
      "roam_action_get": false,
      "roam_action_put": false
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
