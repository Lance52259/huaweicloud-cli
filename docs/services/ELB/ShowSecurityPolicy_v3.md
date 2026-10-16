# ShowSecurityPolicy

查询自定义安全策略详情。[荷兰region不支持自定义安全策略功能，请勿使用。](tag:dt)

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/security-policies/{{security_policy_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --security_policy_id
    required    string    path    **参数解释**：自定义安全策略的ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

```bash
hcloud ELB ShowSecurityPolicy/v3 --cli-profile=profileName --project_id=value --security_policy_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  security_policy.id
    string    **参数解释**：自定义安全策略的ID。
    
    **取值范围**：不涉及
  security_policy.project_id
    string    **参数解释**：自定义安全策略的项目ID。
    
    **取值范围**：不涉及
  security_policy.name
    string    **参数解释**：自定义安全策略的名称。
    
    **取值范围**：不涉及
  security_policy.description
    string    **参数解释**：自定义安全策略的描述。
    
    **取值范围**：不涉及
  security_policy.listeners.[N].id
    string    **参数解释**：监听器ID。
    
    **取值范围**：不涉及
  security_policy.protocols.[N]
    array<string>    **参数解释**：自定义安全策略的TLS协议列表。
    
    **取值范围**：不涉及
  security_policy.ciphers.[N]
    array<string>    **参数解释**：自定义安全策略的加密套件列表。
    
    **取值范围**：不涉及
  security_policy.enterprise_project_id
    string    **参数解释**：资源所属的企业项目ID。
    
    **取值范围**：
    - "0"：表示资源属于default企业项目。
    - UUID格式的字符串，表示非默认企业项目。
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  security_policy.created_at
    string    **参数解释**：创建时间。
    
    **取值范围**：格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
  security_policy.updated_at
    string    **参数解释**：更新时间。
    
    **取值范围**：格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "dab5d1de-c115-4623-b21d-363478fa0af4",
  "security_policy": {
    "ciphers": [
      "AES128-SHA",
      "AES256-GCM-SHA384",
      "ECDHE-ECDSA-AES128-GCM-SHA256",
      "ECDHE-RSA-AES256-GCM-SHA384",
      "ECDHE-RSA-AES256-SHA",
      "TLS_AES_128_GCM_SHA256",
      "TLS_AES_256_GCM_SHA384",
      "TLS_CHACHA20_POLY1305_SHA256",
      "TLS_AES_128_CCM_SHA256",
      "TLS_AES_128_CCM_8_SHA256"
    ],
    "created_at": "2021-03-20T09:48:14Z",
    "description": "",
    "enterprise_project_id": "0",
    "id": "c73e0138-9bdc-40fb-951e-6a1598266ccd",
    "listeners": [
      {
        "id": "8e92b7c3-cdae-4039-aa62-c76d09a5950a"
      }
    ],
    "name": "update_securitypolicy",
    "project_id": "7a9941d34fc1497d8d0797429ecfd354",
    "protocols": [
      "TLSv1",
      "TLSv1.1",
      "TLSv1.2",
      "TLSv1.3"
    ],
    "updated_at": "2021-03-20T12:45:50Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
