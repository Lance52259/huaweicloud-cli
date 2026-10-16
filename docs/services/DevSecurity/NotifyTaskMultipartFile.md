# NotifyTaskMultipartFile

结束上传分片文件任务

- 云服务：DevSecurity（DevSecurity）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/sbc/task/multipart/notify`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --file_name
    required    string    body    文件名称
  --file_path
    required    string    body    文件路径
  --upload_id
    required    string    body    文件分片ID，通过“创建上传分片文件任务”接口获取响应中的upload_id字段值。
```

## 请求示例

```bash
hcloud DevSecurity NotifyTaskMultipartFile --cli-profile=profileName --project_id=value --file_name=value --file_path=value --upload_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.file_path
    string    文件路径
  data.file_name
    string    文件名称
  data.upload_id
    string    文件分片ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "file_name": "test",
    "file_path": "/secbinarycheck/pre-signed/2024/01/01/00000000-0000-0000-0000-000000000000",
    "upload_id": "00000000000000000000000000000000"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
