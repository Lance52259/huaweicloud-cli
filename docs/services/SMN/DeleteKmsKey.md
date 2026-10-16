# DeleteKmsKey

删除主题绑定的密钥。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/notifications/topics/{{topic_urn}}/kms/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    当前已绑定密钥的资源ID。
  --topic_urn
    required    string    path    Topic的唯一的资源标识，可通过[查询主题列表](smn_api_51004.xml)获取该标识。
```

## 请求示例

```bash
hcloud SMN DeleteKmsKey --cli-profile=profileName --project_id=value --id=value --topic_urn=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "8d26f183dbb0436cb74634c0867a051b"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "SMN.00013056",
  "error_msg": "The kms key id is not available.",
  "request_id": "e1e39d73d4d6409998fffc846b7e8850"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
