# CreateUserFolderAssignment

创建个人文件夹并创建对应文件系统，已存在对应目录时，仅更新策略不会重复创建目录。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cloud-storages/{{storage_id}}/actions/create-folder`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --storage_id
    required    string    path    WKS存储ID。
  --items.[N].attach_id
    required    string    body    目标用户id。
  --items.[N].attach_name
    required    string    body    目标用户。
  --items.[N].action_get
    optional    boolean    body    云存储于本地设备的权限，下载：
    true : 允许下载。
    false: 不允许下载。
  --items.[N].action_put
    optional    boolean    body    云存储于本地设备的权限，上传：
    true : 允许上传。
    false: 不允许上传。
  --items.[N].file_system_quota
    optional    integer    body    配额。
  --items.[N].roam_action_get
    optional    boolean    body    云存储于云桌面/云应用权限，下载：
    true : 允许下载。
    false: 不允许下载。
  --items.[N].roam_action_put
    optional    boolean    body    云存储于云桌面/云应用权限，上传：
    true : 允许上传。
    false: 不允许上传。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp CreateUserFolderAssignment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp CreateUserFolderAssignment --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "items": [
      {
        "action_get": true,
        "action_put": true,
        "attach_id": "xxx-xxx-x-xxx",
        "attach_name": "USER001***@local.com",
        "file_system_quota": 2147483647,
        "roam_action_get": true,
        "roam_action_put": true
      }
    ]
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
hcloud WorkspaceApp CreateUserFolderAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items.[N].id
    string    存储分配的唯一标识符。
  items.[N].region_id
    string    区域ID。
  items.[N].tenant_id
    string    租户ID。
  items.[N].domain_id
    string    域ID。
  items.[N].folder_name
    string    文件夹名称。
  items.[N].attach
    string    用户名称。
  items.[N].attach_id
    string    用户ID。
  items.[N].attach_type
    string    关联对象类型：
    * `USER` -  用户
    * `USER_GROUP` - 用户组
  items.[N].error_message
    string    错误信息。
  items.[N].is_success
    boolean    是否创建成功。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "attach": "psc",
      "attach_id": "e8be1ecbae8b49ac9ad30124dbe9d41e",
      "attach_type": "USER",
      "domain_id": "06efbb8c1100d47c0f20c00d54efeba0",
      "folder_name": "My Files1",
      "id": "842486659197960192",
      "is_success": true,
      "region_id": "cn-north-7",
      "tenant_id": "5be809d45f1a4bb39c6c9256efe00adf"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
