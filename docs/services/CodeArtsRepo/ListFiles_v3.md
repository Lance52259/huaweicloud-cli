# ListFiles

获取一个仓库下特定分支指定文件内容

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v1/repositories/{{repository_uuid}}/branch/{{branch_name}}/file`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --branch_name
    required    string    path    分支名称
  --repository_uuid
    required    string    path    仓库id
  --path
    required    string    query    文件路径
```

## 请求示例

```bash
hcloud CodeArtsRepo ListFiles/v3 --cli-profile=profileName --branch_name=value --repository_uuid=value --path=value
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
    string    文件名称
  result.file_path
    string    文件路径
  result.size
    string    文件大小
  result.encoding
    string    编码类型
  result.ref
    string    分支名称
  result.blob_id
    string    文件块id
  result.file_type
    string    文件类型
  result.content
    string    文件内容
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "blob_id": "75c19b5b1904a72c8a9959c98ae6884d0ace0279",
      "content": "RUVFRUVFRUU=",
      "encoding": "base64",
      "file_name": "README.md",
      "file_path": "README.md",
      "file_type": "text/plain; charset=utf-8",
      "ref": "master",
      "size": 666
    }
  ],
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
