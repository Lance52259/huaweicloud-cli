# UpdateTenantRepoEncryptionSetting

修改当前租户的仓库加密配置

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/tenants/{{tenant_id}}/repo-encryption/setting`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo UpdateTenantRepoEncryptionSetting/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo UpdateTenantRepoEncryptionSetting/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cmk_key_id": "string",
    "cmk_key_name": "string",
    "default_encryption_enabled": true,
    "encryption_type": "string",
    "tenant_id": "string"
  },
  "path": {
    "tenant_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo UpdateTenantRepoEncryptionSetting/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tenant_id
    string    **参数解释：**
    租户id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  encryption_type
    string    **参数解释：**
    加密类型。
    **取值范围：**
    KMS表示开启KMS加密，normal或者null表示未开启KMS加密。
  default_encryption_enabled
    boolean    **参数解释：**
    是否开启租户下默认加密设置。
  cmk_key_name
    string    **参数解释：**
    加密主密钥的名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  cmk_key_id
    string    **参数解释：**
    加密主密钥的id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  id
    integer    **参数解释：**
    记录id。
  key_state
    string    **参数解释：**
    加密主密钥key的状态。
    **取值范围：**
    1表示待激活状态,2 表示启用状态,3 表示禁用状态,4 表示计划删除状态,5 表示等待导入状态。
  region
    string    **参数解释：**
    当前region 。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  region_type
    string    **参数解释：**
    region类型。
    **取值范围：**
    字符串长度不少于1，不超过1000。
```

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
