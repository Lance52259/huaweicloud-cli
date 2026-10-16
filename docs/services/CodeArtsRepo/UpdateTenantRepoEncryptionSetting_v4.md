# UpdateTenantRepoEncryptionSetting

修改当前租户的仓库加密配置

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/tenants/{{tenant_id}}/repo-encryption/setting`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenant_id
    required    string    path    **参数解释：**
    租户id
  --cmk_key_id
    optional    string    body    **参数解释：**
    加密主密钥的id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  --cmk_key_name
    optional    string    body    **参数解释：**
    加密主密钥的名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  --default_encryption_enabled
    optional    boolean    body    **参数解释：**
    是否开启租户下默认加密设置。
  --encryption_type
    optional    string    body    **参数解释：**
    加密类型。
    **取值范围：**
    KMS表示开启KMS加密，normal或者null表示未开启KMS加密。
  --tenant_id
    optional    string    body    **参数解释：**
    租户id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo UpdateTenantRepoEncryptionSetting/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo UpdateTenantRepoEncryptionSetting/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cmk_key_id": "value",
    "cmk_key_name": "value",
    "default_encryption_enabled": true,
    "encryption_type": "value",
    "tenant_id": "value"
  },
  "path": {
    "tenant_id": "value"
  }
}
```

```bash
hcloud CodeArtsRepo UpdateTenantRepoEncryptionSetting/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cmk_key_id": "7308c1b8-557f-453a-aef7-28643f49cf1e",
  "cmk_key_name": "test111",
  "default_encryption_enabled": false,
  "encryption_type": "KMS",
  "id": 8,
  "key_state": 2,
  "region": "cn-north-7",
  "region_type": "primary",
  "tenant_id": "159b65b41ead484d8ddff250a4731781"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
