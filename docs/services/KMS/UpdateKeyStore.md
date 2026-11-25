# UpdateKeyStore

仅XKS类型的密钥库支持更新访问凭证信息

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`PUT /v1.0/{{project_id}}/keystores/{{keystore_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --keystore_id
    required    string    path    **参数解释：**
    密钥库ID
    **约束限制：**
    满足正则表达式"[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$"
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --proxy_access_key_id
    required    string    body    访问XKS-Proxy的凭据ID
  --proxy_secret_access_key
    required    string    body    访问XKS-Proxy的凭据Key
```

## 请求示例

```bash
hcloud KMS UpdateKeyStore --cli-profile=profileName --project_id=value --keystore_id=value --proxy_access_key_id=value --proxy_secret_access_key=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  keystore.keystore_id
    string    密钥库ID
  keystore.keystore_state
    string    密钥库状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "keystore": {
    "keystore_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e",
    "keystore_state": "3"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
