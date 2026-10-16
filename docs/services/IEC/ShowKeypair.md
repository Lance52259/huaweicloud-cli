# ShowKeypair

查询密钥信息列表。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/os-keypairs/{{keypair_name}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --keypair_name
    required    string    path    密钥名称
```

## 请求示例

```bash
hcloud IEC ShowKeypair --cli-profile=profileName --keypair_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    密钥名称。
  public_key
    string    密钥对应publicKey信息。
  user_id
    string    用户ID。
  fingerprint
    string    密钥对应指纹信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "fingerprint": "SHA256:vqILnOoQ+aRoQLylIwFcCAxETrLqvUBJEznlGqndwNY",
  "name": "PK",
  "public_key": "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABAQC4uGmCeHNac9ToRtbaGIB02iCakFNk76XYsTiHDtRdIVBobTFxCE9Up9RqRAFtgpzSNBeZT6U6u3PoAV3VMjE0ZNg1Uex10lXLVU3PWfORzQG4M3lXnpqjwojlhqIg+Q88iPeyrgMawiR5If2kQ6xAkPI+4Yyc2JQn2HqV2LxE/rV42JpYEXpilveHW4urfDl9azDe3v9fmAOXq7dXzdGDCTiNMWzxj7B0jnuBiTkGxd9yTErip019O87bAdzrpSD5AZgmeHmW7LAG8GpE820xiiTIGrNONfojGdVzicc88OF/Y4r/GhCBpLC79jKa6dxnwHs4a8+u/ynuafZxvBrH Generated-by-Nova\n",
  "user_id": "dc36c78ad96f42e394f3221bf7c17166"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
