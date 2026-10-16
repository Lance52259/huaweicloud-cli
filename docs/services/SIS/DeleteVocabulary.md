# DeleteVocabulary

通过热词表id删除热词表。

- 云服务：SIS（SIS）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/asr/vocabularies/{{vocabulary_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vocabulary_id
    required    string    path    热词表id。
```

## 请求示例

```bash
hcloud SIS DeleteVocabulary --cli-profile=profileName --project_id=value --vocabulary_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  vocabulary_id
    string    删除的热词表的名称。
  message
    string    删除成功的消息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "success",
  "vocabulary_id": "CFD08A32-6176-4ad7-92F9-11ED015C8109"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "SIS.0201",
  "error_msg": "***"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
