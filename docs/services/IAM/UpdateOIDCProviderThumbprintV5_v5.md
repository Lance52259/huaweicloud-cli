# UpdateOIDCProviderThumbprintV5

该接口可以用一个新的指纹列表替换与 OIDC 提供商关联的现有指纹列表。通常，您仅在身份提供商证书更改时才需要更新指纹，这种情况一般很少发生。但是，如果提供商的证书发生了变化，而您又没有更新指纹，那么任何尝试切换代入与该 OIDC 提供商相关的 信任委托都将失败。

**注意：**
IAM 使用自己的信任根证书颁发机构 (CAs) 库来验证 JSON Web Key Set (JWKS) 端点的 TLS 证书，从而确保与 OIDC 身份提供商 (IdPs) 的通信安全。如果您的 OIDC IdP 依赖于不是由这些受信任 CA 之一签名的证书，那么我们才会使用 IdP 配置中设置的指纹来确保通信安全。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`PUT /v5/oidc-providers/{{provider_id}}/thumbprint`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --provider_id
    required    string    path    提供商ID，长度为1到64个字符，只包含字母、数字和"-"的字符串。
  --thumbprints.[N]
    required    array<string>    body    **参数解释**：
    OIDC 身份提供商的服务器证书指纹列表。
    
    **约束限制**：
    列表元素数量取值范围为[1,5]个，每个元素字符串长度为64。
    
    **取值范围**：
    不涉及。
    
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud IAM UpdateOIDCProviderThumbprintV5/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM UpdateOIDCProviderThumbprintV5/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "thumbprints": [
      {}
    ]
  },
  "path": {
    "provider_id": "value"
  }
}
```

```bash
hcloud IAM UpdateOIDCProviderThumbprintV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 409）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
