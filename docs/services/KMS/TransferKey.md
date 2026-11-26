# TransferKey

用于将密钥从一个密钥空间转移到另一个密钥空间
- ASSIGN：将密钥分配给目标密钥空间，仅支持对称密钥，且密钥必须未属于任何密钥空间。

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/key-spaces/transfer-key`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --key_id
    required    string    body    **参数解释：**
    待转移的密钥ID
    **约束限制：**
    满足正则表达式^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --target_keyspace_id
    required    string    body    **参数解释：**
    目标密钥空间ID
    **约束限制：**
    满足正则表达式^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --transfer_mode
    optional    string    body    **参数解释：**
    转移模式
    **约束限制：**
    ASSIGN模式仅支持对称密钥，且密钥必须未属于任何密钥空间，目标密钥空间类型需与密钥所属keystore类型匹配；
    **取值范围：**
    - ASSIGN：将密钥分配给目标密钥空间
    **默认取值：**
    ASSIGN
```

## 请求示例

```bash
hcloud KMS TransferKey --cli-profile=profileName --project_id=value --key_id=value --target_keyspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  key_id
    string    **参数解释：**
    转移后密钥的ID
    **取值范围：**
    不涉及
  keyspace_id
    string    **参数解释：**
    密钥所属的目标密钥空间ID
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "key_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e",
  "keyspace_id": "18ab79ed-2c9e-411a-bdce-3517e2caac17"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
