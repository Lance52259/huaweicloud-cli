# CreateKmsKey

为主题绑定KMS密钥。KMS密钥于绑定后五分钟生效，生效后该主题下发布的消息（确认订阅消息、取消订阅消息、主题消息）均使用指定密钥的数据密钥进行加解密，并将消息内容在SMN服务内部加密传输。执行绑定KMS密钥时，用户需要先在IAM处创建名为smn_kms_agency的委托，并将资源操作权限授权给SMN服务。SMN会使用该委托进行创建数据密钥操作。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/notifications/topics/{{topic_urn}}/kms`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --topic_urn
    required    string    path    Topic的唯一的资源标识，可通过[查询主题列表](smn_api_51004.xml)获取该标识。
  --key_id
    required    string    body    在DEW服务上创建的用户主密钥对应的密钥ID，具体参考在DEW服务上创建密钥章节。
```

## 请求示例

```bash
hcloud SMN CreateKmsKey --cli-profile=profileName --project_id=value --topic_urn=value --key_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  id
    string    所使用密钥对应的ID。该ID由SMN生成，是主题下的该密钥的唯一标识ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "df9831e92dc24c289c0048170f61d5ad",
  "request_id": "44a8e3a585ab4da3954579f5d76ab626"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "SMN.00013056",
  "error_msg": "The kms key id is not available.",
  "request_id": "12641f59208d4114a86aace62897980d"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "code": "SMN.0001",
  "message": "No permission to request resources.",
  "request_id": "1b261437accc427da6c43eec2fc7e324"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "SMN.00010008",
  "error_msg": "Topic information is not found.",
  "request_id": "cfa7a869d1404329adff10ac4bea9308"
}
```
### 错误响应示例（HTTP 409）

```json
{
  "error_code": "SMN.00013049",
  "error_msg": "Kms key already exists.",
  "request_id": "03651b5ef1da4b3d9545036d2a954d7f"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SMN.00013054",
  "error_msg": "Failed to save kms key.",
  "request_id": "cfa7a869d1404329adff10ac4bea9308"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
