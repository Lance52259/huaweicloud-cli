# ShowKeyPolicy

查询密钥策略

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/kms/key-policies/{{policy_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_id
    required    string    path    **参数解释：**
    密钥策略ID。
    **约束限制：**
    不涉及
    **取值范围：**
    UUID格式，字符长度36-36。
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud KMS ShowKeyPolicy --cli-profile=profileName --project_id=value --policy_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policy_id
    string    **参数解释：**
    密钥策略ID
    **取值范围：**
    不涉及
  policy_name
    string    **参数解释：**
    密钥策略名称
    **取值范围：**
    不涉及
  keyspace_id
    string    **参数解释：**
    密钥空间ID
    **取值范围：**
    不涉及
  policy.version
    string    **参数解释：**
    密钥策略版本
    **取值范围：**
    不涉及
  policy.validity_period.start_time
    string    **参数解释：**
    密钥策略生效时间
    **取值范围：**
    不涉及
  policy.validity_period.end_time
    string    **参数解释：**
    密钥策略截止时间
    **取值范围：**
    不涉及
  policy.allowed_access_point.[N]
    array<string>    **参数解释：**
    允许访问的接入点ID列表
    **取值范围：**
    不涉及
  policy.allowed_data_security_zone.[N]
    array<string>    **参数解释：**
    允许访问的数据安全专区ID列表
    **取值范围：**
    不涉及
  description
    string    **参数解释：**
    密钥策略描述信息
    **取值范围：**
    不涉及
  created_by
    string    **参数解释：**
    密钥策略创建人
    **取值范围：**
    不涉及
  create_time
    string    **参数解释：**
    密钥策略创建时间
    **取值范围：**
    不涉及
  last_modify_time
    string    **参数解释：**
    密钥策略最近修改时间
    **取值范围：**
    不涉及
  last_access_time
    string    **参数解释：**
    密钥策略最近访问时间
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2026-06-02T02:39:08Z",
  "created_by": "0c4a17e3c0f6436f89340a8a985c644b",
  "description": "string",
  "keyspace_id": "string",
  "last_access_time": "string",
  "last_modify_time": "2026-06-02T02:39:08Z",
  "policy": "string",
  "policy_id": "84e49084-d68a-413b-ad5b-d191209d0fc0",
  "policy_name": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
