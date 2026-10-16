# ShowIpdAttachmentByWorkItemId

查询工作项附件列表

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v1/ipdprojectservice/projects/{{project_id}}/attachments`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --issue_id
    required    string    query    工作项Id
  --source_project_id
    optional    string    query    原始需求跨项目时，提出项目Id
```

## 请求示例

```bash
hcloud ProjectMan ShowIpdAttachmentByWorkItemId --cli-profile=profileName --project_id=value --issue_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求状态
  message
    string    信息
  result.[N].id
    string    附件Id
  result.[N].issue_id
    string    附件所属工作项Id
  result.[N].disk_directory
    string    在服务器存储的相对路径
  result.[N].file_size
    string    附件大小，单位为Byte，单个附件最大为200MB
  result.[N].store_filename
    string    附件原名称
  result.[N].title
    string    附件在数据库中存储的名称。格式为uuid+.扩展名
  result.[N].modified_by.id
    string    用户Id
  result.[N].modified_by.name
    string    用户名称
  result.[N].modified_by.nick_name
    string    用户昵称
  result.[N].created_by.id
    string    用户Id
  result.[N].created_by.name
    string    用户名称
  result.[N].created_by.nick_name
    string    用户昵称
  result.[N].attachment_type
    string    附件类型，即文件扩展名
  result.[N].created_date
    string    附件上传时间的时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": null,
  "result": [
    {
      "attachment_type": "xlsx",
      "created_by": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "devcloud_devcloud_s00404480_01",
        "nick_name": "测试账号"
      },
      "created_date": "1712631097000",
      "disk_directory": "/projects/68158c24d6d14e48bab08befefae150f/attachments/59ab41b6746b4809a065e3896fdf2ede.xlsx",
      "file_size": "79234",
      "id": "984409429450334208",
      "issue_id": "984407816014831616",
      "modified_by": {
        "id": "a360371833bf4c558f796fd707b44daf",
        "name": "devcloud_devcloud_s00404480_01",
        "nick_name": "测试账号"
      },
      "store_filename": "IPD系统设备-缺陷-导入模板.xlsx",
      "title": "59ab41b6746b4809a065e3896fdf2ede.xlsx"
    }
  ],
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
