# ListKeypairs

查询密钥信息列表。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/os-keypairs`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    查询返回keypair列表当前页面的数量。
    取值范围：0~1000。
  --name
    optional    string    query    根据名称查询keypair列表。
  --offset
    optional    integer    query    偏移量。
    当前偏移量，默认为0。
```

## 请求示例

```bash
hcloud IEC ListKeypairs --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].name
    string    密钥名称。
  [N].public_key
    string    密钥对应publicKey信息。
  [N].user_id
    string    用户ID。
  [N].fingerprint
    string    密钥对应指纹信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "fingerprint": "SHA256:FXPuVsVDpXn9Ce3BJz4qVgMso4U+Ehn2GkioiFdSfsA",
    "name": "KeyPair-3c5d",
    "public_key": "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABAQCmXY7YzR4A8PFU6xHn2EHyqQOClpX6E1RU+eWNXZ2MJzQz8g/uH0C5JCozraM3WzISAnYGO7dgGRs+6jB+m8fA4gZi4SDobII2FrOUmf48UDYyqgFPUlCEHLbbEDp//DtR/d9hrjW7YRn0ppUhlbmYGuO6oWdGRXwXBbW1ieZaVIZA+pem/Hl4AmhrQVVBNqYL419ZNW235t7JDcgLa6ie6A0JKdYhsuKg7KyCEZt+5oc6LmS+aeDQP/zW3HUhE919Y9QQGhvx3lgXtQeCMn/0PbuBK+nzixL2+8Resz6g22n/SiAP8pnfpacJZysmHTF6Qikwmkpf/UU//SiZ0bIp Generated-by-Nova\n",
    "user_id": "dc36c78ad96f42e394f3221bf7c17166"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
