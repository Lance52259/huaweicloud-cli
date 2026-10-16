# ExportPrivateKey

导出指定密钥对的私钥。

- 云服务：KPS（KPS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/keypairs/private-key/export`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --keypair.name
    required    string    body    SSH密钥对名称。
```

## 请求示例

```bash
hcloud KPS ExportPrivateKey --cli-profile=profileName --project_id=value --keypair.name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  keypair.name
    string    SSH密钥对的名称。
  keypair.private_key
    string    SSH密钥对的私钥
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "keypair": {
    "name": "demo2",
    "private_key": "-----BEGIN RSA PRIVATE KEY-----..."
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "KPS.XXX",
  "error_msg": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
