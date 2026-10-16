# UpdateKmsKey

更新密钥ID。执行更新KMS密钥时，用户需要先在IAM处创建名为smn_kms_agency的委托，并将对应的资源操作权限授权给SMN服务。SMN会使用该委托进行查询密钥状态和创建数据密钥操作。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/notifications/topics/{{topic_urn}}/kms/{{id}}`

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
  --key_id
    required    string    body    在DEW服务上创建的用户主密钥对应的密钥ID，具体参考在DEW服务上创建密钥章节。
```

## 请求示例

```bash
hcloud SMN UpdateKmsKey --cli-profile=profileName --project_id=value --id=value --topic_urn=value --key_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  id
    string    主题下密钥的唯一标识ID。该ID由SMN自动生成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "9a719209230d4ce19058c1ef10011d7b",
  "request_id": "169f9f6efc6d4da09dd106da6038d954"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "SMN.00013064",
  "error_msg": "The kms key resource id is not available.",
  "request_id": "cfe44dcb8ebc4cf48fe704be08375bcc"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "SMN.00000005",
  "error_msg": "Invalid token.",
  "request_id": "c8b2f5d6891d44dca2e42c2295a9d1f9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
