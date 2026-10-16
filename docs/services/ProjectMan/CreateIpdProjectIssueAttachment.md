# CreateIpdProjectIssueAttachment

上传issue附件

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v1/ipdprojectservice/projects/{{project_id}}/issues/{{issue_id}}/attachments/upload`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --issue_id
    required    string    path    工作项Id
  --attachment
    required    file    formData    附件文件， 最大上传大小为200M
```

## 请求示例

1. 执行 `hcloud ProjectMan CreateIpdProjectIssueAttachment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan CreateIpdProjectIssueAttachment --skeleton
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
hcloud ProjectMan CreateIpdProjectIssueAttachment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  message
    string    返回信息
  result.[N].attachment_type
    string    附件类型
  result.[N].created_by
    object    创建人信息
  result.[N].created_date
    string    创建时间
  result.[N].description
    string    附件描述
  result.[N].disk_directory
    string    存储路径
  result.[N].filesize
    string    文件大小
  result.[N].id
    string    文件id
  result.[N].modified_by
    object    更新人信息
  result.[N].store_filename
    string    文件名称
  result.[N].title
    string    文件hash名称
  result.[N].workitem_id
    string    工作项id
  status
    string    返回状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"status\": \"success\",\n    \"message\": null,\n    \"result\": [\n        {\n            \"id\": \"885253285802455040\",\n            \"workitem_id\": \"885184223792504833\",\n            \"disk_directory\": \"/projects/a2647f4187a44cc7a3223dede0572d7b/attachments/66411944a2234067b33287cc35d43765.jpg\",\n            \"filesize\": \"41239\",\n            \"store_filename\": \"20210912-001541(WeLinkPC)1.jpg\",\n            \"title\": \"66411944a2234067b33287cc35d43765.jpg\",\n            \"description\": null,\n            \"attachment_type\": \"jpg\",\n            \"created_date\": \"1688990430000\"\n        }\n    ]\n}"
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
