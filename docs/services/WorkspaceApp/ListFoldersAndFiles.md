# ListFoldersAndFiles

查询指定目录下文件夹和文件信息

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cloud-storages/actions/list-folder-files`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --folder_url
    required    string    query    查询文件夹路径
  --user_name
    required    string    query    用户名
  --cloud_storage_assignment_id
    optional    string    query    个人文件夹ID。(用户拥有多个文件夹时，如果不传个人文件夹id则选择最早创建的文件系统进行文件查询)
  --limit
    optional    integer    query    列举文件系统的最大数目，返回的文件系统列表将是按照字典顺序的最多前 limit 个，默认取值为1000。
  --marker
    optional    string    query    指定一个标识符，从该标识符以后按文件名的字典顺序返回文件列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp ListFoldersAndFiles --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ListFoldersAndFiles --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cloud_storage_assignment_id": "value",
    "folder_url": "value",
    "limit": 1,
    "marker": "value",
    "user_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp ListFoldersAndFiles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  location
    string    文件系统所在区域代号。
  prefix
    string    文件名的绝对路径的前缀。
  files.[N].file_name
    string    文件名称。
  files.[N].size
    integer    文件大小。
  files.[N].content_type
    string    文件的MIME类型。
  folders.[N].prefix
    string    文件夹名称。
  folders.[N].inode_no
    integer    文件inode。
  marker
    string    本次列举的文件的起始位置，默认为空。
  next_marker
    string    下次列举请求的的起始位置，默认为空。
  max_keys
    integer    本次列举可以返回的最大文件数量，非本次列举返回的数量，取入参与系统默认值的小值为准。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "files": {
    "content_type": ".txt",
    "file_name": "My Files/backup/aaa.pptx",
    "size": 1232321
  },
  "folders": {
    "inode_no": 123431232,
    "prefix": "My Files/backup/20250425152345"
  },
  "location": "cn-north-7",
  "marker": "fqwfqgvsdgbgweg",
  "max_keys": 1000,
  "next_marker": "fqwfqgvsdgbg1234",
  "prefix": "/My Files"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
