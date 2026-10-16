# NovaShowKeypair

根据SSH密钥名称查询指定SSH密钥。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v2.1/{{project_id}}/os-keypairs/{{keypair_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --OpenStack-API-Version
    optional    string    header    微版本头
  --keypair_name
    required    string    path    密钥名称信息。
```

## 请求示例

```bash
hcloud ECS NovaShowKeypair --cli-profile=profileName --project_id=value --keypair_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  keypair.public_key
    string    密钥对应publicKey信息。
  keypair.name
    string    密钥名称。
  keypair.fingerprint
    string    密钥对应指纹信息。
  keypair.created_at
    string    密钥创建时间。
  keypair.deleted
    boolean    密钥删除标记。 
    
    - true，表示密钥已被删除。 
    
    - false，表示密钥未被删除。
  keypair.deleted_at
    string    密钥删除时间。
  keypair.id
    integer    密钥ID。
  keypair.updated_at
    string    密钥更新时间。
  keypair.user_id
    string    密钥所属用户信息。
  keypair.type
    string    密钥类型，默认“ssh”
    
    微版本2.2以上支持
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "keypair": {
    "created_at": "2014-05-07T12:06:13.681238",
    "deleted": false,
    "deleted_at": null,
    "fingerprint": "9d:00:f4:d7:26:6e:52:06:4c:c1:d3:1d:fd:06:66:01",
    "id": 1,
    "name": "keypair-3582d8b7-e588-4aad-b7f7-f4e76f0e4314",
    "public_key": "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABAQDYJrTVpcMwFqQy/oMvtUSRofZdSRHEwrsX8AYkRvn2ZnCXM+b6+GZ2NQuuWj+ocznlnwiGFQDsL/yeE+/kurqcPJFKKp60mToXIMyzioFxW88fJtwEWawHKAclbHWpR1t4fQ4DS+/sIbX/Yd9btlVQ2tpQjodGDbM9Tr9/+/3i6rcR+EoLqmbgCgAiGiVV6VbM2Zx79yUwd+GnQejHX8BlYZoOjCnt3NREsITcmWE9FVFy6TnLmahs3FkEO/QGgWGkaohAJlsgaVvSWGgDn2AujKYwyDokK3dXyeX3m2Vmc3ejiqPa/C4nRrCOlko5nSgV/9IXRx1ERImsqZnE9usB Generated-by-Nova\n",
    "updated_at": null,
    "user_id": "fake"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
