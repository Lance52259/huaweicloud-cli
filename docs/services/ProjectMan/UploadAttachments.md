# UploadAttachments

上传工作项附件

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v4/projects/{{project_id}}/issues/{{issue_id}}/attachments/upload`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --issue_id
    required    string    path    工作项id
  --attachment
    required    file    formData    附件文件， 最大上传大小为50M
```

## 请求示例

1. 执行 `hcloud ProjectMan UploadAttachments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan UploadAttachments --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "attachment": "path/to/file"
  },
  "path": {
    "issue_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ProjectMan UploadAttachments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    关联id
  issue_id
    integer    工作项id
  project_id
    string    项目id
  disk_filename
    string    云盘存贮名
  file_name
    string    文件名
  size
    string    文件大小
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "disk_filename": "adfadsfasdfa.jpg",
  "file_name": "demo.jpg",
  "id": "1234,",
  "issue_id": "1232,",
  "project_id": "2c42a6d37ccc4197bf0b3dbe91be021a",
  "size": "1233"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
