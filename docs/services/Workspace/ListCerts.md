# ListCerts

查询CA证书列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/certmanager/private-certificate-authorities`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页显示的数量。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
```

## 请求示例

```bash
hcloud Workspace ListCerts --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cert_list.[N].tenant_id
    string    租户id。
  cert_list.[N].cert_id
    string    证书id。
  cert_list.[N].common_name
    string    证书名。
  cert_list.[N].type
    string    证书类型ROOT, SUBORDINATE。
  cert_list.[N].status
    string    证书状态 DISABLE,ENABLE,EXPIRED,DELETE。
  cert_list.[N].key_algorithm
    string    密钥生成算法 RSA-2048,RSA-3072。
  cert_list.[N].signature_algorithm
    string    签名哈希算法。
  cert_list.[N].apply
    string    应用场景。
  cert_list.[N].not_before
    string    生效时间。
  cert_list.[N].not_after
    string    过期时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cert_list": [
    {
      "apply": "应用场景",
      "cert_id": "f8bc69a2c3284a19ad647df12741f09c",
      "common_name": "api_test",
      "key_algorithm": "RSA-2048",
      "not_after": "2025-08-01 00:00:00",
      "not_before": "2024-08-01 00:00:00",
      "signature_algorithm": "SHA-256",
      "status": "ENABLE",
      "tenant_id": "0e1bf150b98090672f86c0054d25ce9b",
      "type": "ROOT"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
