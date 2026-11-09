# TransferFilePre

文件预流转，在接收方接收文件前返回可用的文件路径，如果接收方不存在当前获取文件的同名文件，则不修改返回，否则返回新的可用的文件名。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cloud-storages/actions/pre-transfer-file`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --file_acc_code
    required    string    body    文件提取码。
  --file_code
    required    string    body    文件编码。
  --file_name
    required    string    body    待流转的文件名称，不包含完整路径。
  --user_name
    required    string    body    分享者或接收者的用户标识。
  --file_system_name
    optional    string    body    文件系统名称。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp TransferFilePre --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp TransferFilePre --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "file_acc_code": "1a2Iu1qe",
    "file_code": "4323sd2sa7d11as151da1sd26",
    "file_name": "study.txt",
    "file_system_name": "b3253213-f9ab-48c5-9d4e-2c4dfd995b84",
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
hcloud WorkspaceApp TransferFilePre --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  target_file_url
    string    待流转文件url。
  file_system_name
    string    文件系统名称。
  folder_name
    string    用户可自定义的文件夹名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "file_system_name": "b3253213-f9ab-48c5-9d4e-2c4dfd995b84",
  "folder_name": "user001",
  "target_file_url": "https://1231231324"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
