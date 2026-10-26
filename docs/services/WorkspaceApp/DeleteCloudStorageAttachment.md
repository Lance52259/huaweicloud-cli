# DeleteCloudStorageAttachment

删除个人存储目录，对应文件系统也将删除，个人目录中的数据也将永久删除且无法恢复。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cloud-storages/{{storage_id}}/actions/delete-folder`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --storage_id
    required    string    path    WKS存储ID。
  --items.[N]
    optional    array<string>    body    用户id。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp DeleteCloudStorageAttachment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp DeleteCloudStorageAttachment --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "items": [
      {}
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
hcloud WorkspaceApp DeleteCloudStorageAttachment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
