# ShowFile

获取仓库中文件的信息，如名称、大小、内容。请注意，文件内容是Base64编码的。

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v2/projects/{{repo_id}}/repository/files/{{file_path}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --file_path
    required    string    path    Url编码的新文件的完整路径。
  --repo_id
    required    integer    path    仓库短id
  --ref
    required    string    query    commit id，仓库的branch名或tag名
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowFile/v3 --cli-profile=profileName --file_path=value --repo_id=1 --ref=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error.code
    string    错误码
  error.message
    string    错误信息
  result.file_name
    string    文件名
  result.file_path
    string    文件路径
  result.size
    integer    文件大小
  result.encoding
    string    文件编码
  result.content_sha256
    string    sha256编码的文件内容
  result.ref
    string    分支名
  result.blob_id
    string    blob sha
  result.commit_id
    string    提交对应的SHA id
  result.last_commit_id
    string    最后一个提交对应的SHA id
  result.content
    string    base64编码的文件内容
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "blob_id": "3325fa3142fd66fedc8c3a5218b417f561e0ea2f",
    "commit_id": "a772945ec2765e322cc83e0f467f394effa22cf3",
    "content": "NDU0NTQ1NDQ1",
    "content_sha256": "e16f4f6c41a79d120484774a625bea8a3c3dcb655aa7c7e793ac48639dc63944",
    "encoding": "base64",
    "file_name": "README.md",
    "file_path": "README.md",
    "last_commit_id": "a772945ec2765e322cc83e0f467f394effa22cf3",
    "ref": "master",
    "size": 9
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
