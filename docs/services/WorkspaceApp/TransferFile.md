# TransferFile

云存储文件流转与分享，根据不同的transfer_type实现个人文件上传到共享文件夹，从共享文件夹拉取文件到个人文件夹。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cloud-storages/actions/transfer-file`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --file_url
    required    string    body    待流转文件url。
  --transfer_type
    required    integer    body    操作方式, 0:个人->共享, 1:共享->个人。
  --user_name
    required    string    body    分享者或接收者的用户标识。
  --file_acc_code
    optional    string    body    文件提取码(仅接收文件使用，从分享返回体获取)。
  --file_code
    optional    string    body    文件编码(仅接收文件使用，从分享返回体获取)。
  --file_system_name
    optional    string    body    文件系统名称。
  --target_file_url
    optional    string    body    目标文件url。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp TransferFile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp TransferFile --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "file_acc_code": "1231231324",
    "file_code": "1231231324",
    "file_system_name": "b3253213-f9ab-48c5-9d4e-2c4dfd995b84",
    "file_url": "https://1231231324",
    "target_file_url": "My Files/downloads/",
    "transfer_type": 0,
    "user_name": "user001"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp TransferFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  file_url
    string    待流转文件url。
  file_code
    string    文件编码。
  file_acc_code
    string    文件提取码。
  file_system_name
    string    文件系统名称。
  folder_name
    string    文件夹名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "file_acc_code": 1231231324,
  "file_code": 1231231324,
  "file_system_name": "b3253213-f9ab-48c5-9d4e-2c4dfd995b84",
  "file_url": "https://1231231324",
  "folder_name": "test"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
