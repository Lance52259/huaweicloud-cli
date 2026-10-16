# CreateSecurityPolicy

创建自定义安全策略。用于在创建HTTPS/TLS监听器时，请求参数中指定security_policy_id来设置监听器的自定义安全策略。

[荷兰region不支持自定义安全策略功能，请勿使用。](tag:dt)

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/security-policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --security_policy.ciphers.[N]
    required    array<string>    body    **参数解释**：自定义安全策略的加密套件列表。
    
    **约束限制**：协议和加密套件必须匹配，即ciphers中必须至少有一种与协议匹配的加密套件。
    
    **取值范围**：ECDHE-RSA-AES256-GCM-SHA384,ECDHE-RSA-AES128-GCM-SHA256,
    ECDHE-ECDSA-AES256-GCM-SHA384,ECDHE-ECDSA-AES128-GCM-SHA256,
    AES128-GCM-SHA256,AES256-GCM-SHA384,ECDHE-ECDSA-AES128-SHA256,
    ECDHE-RSA-AES128-SHA256,AES128-SHA256,AES256-SHA256,
    ECDHE-ECDSA-AES256-SHA384,ECDHE-RSA-AES256-SHA384,
    ECDHE-ECDSA-AES128-SHA,ECDHE-RSA-AES128-SHA,ECDHE-RSA-AES256-SHA,
    ECDHE-ECDSA-AES256-SHA,AES128-SHA,AES256-SHA,CAMELLIA128-SHA,
    DES-CBC3-SHA,CAMELLIA256-SHA,ECDHE-RSA-CHACHA20-POLY1305,
    ECDHE-ECDSA-CHACHA20-POLY1305,TLS_AES_128_GCM_SHA256,
    TLS_AES_256_GCM_SHA384,TLS_CHACHA20_POLY1305_SHA256,
    TLS_AES_128_CCM_SHA256,TLS_AES_128_CCM_8_SHA256
    
    **默认取值**：不涉及
    
    > 协议与加密套件的匹配关系可参考系统安全策略
  --security_policy.protocols.[N]
    required    array<string>    body    **参数解释**：自定义安全策略选择的TLS协议列表。
    
    **约束限制**：不涉及
    
    **取值范围**：TLSv1, TLSv1.1, TLSv1.2, TLSv1.3
    
    **默认取值**：不涉及
  --security_policy.description
    optional    string    body    **参数解释**：自定义安全策略的描述信息。
    
    **约束限制**：不涉及
    
    **取值范围**：0到255个字符。
    
    **默认取值**：不涉及
  --security_policy.enterprise_project_id
    optional    string    body    **参数解释**：资源所属的企业项目ID。创建时不传则资源属于default企业项目，返回enterprise_project_id="0"。
    
    **约束限制**：不能传入空字符串""或不存在的企业项目ID。
    
    **取值范围**：不涉及
    
    **默认取值**："0"
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  --security_policy.name
    optional    string    body    **参数解释**：自定义安全策略的名称。
    
    **约束限制**：不涉及
    
    **取值范围**：0到255个字符。
    
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ELB CreateSecurityPolicy/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB CreateSecurityPolicy/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "security_policy": {
      "ciphers": [
        {}
      ],
      "description": "value",
      "enterprise_project_id": "value",
      "name": "value",
      "protocols": [
        {}
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ELB CreateSecurityPolicy/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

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

### 成功响应示例（HTTP 201）

```json
{
  "request_id": "6b50d914-41f2-4e50-8929-e8a9837dbe75",
  "security_policy": {
    "ciphers": [
      "ECDHE-ECDSA-AES128-SHA",
      "TLS_AES_128_GCM_SHA256",
      "TLS_AES_128_CCM_8_SHA256"
    ],
    "created_at": "2021-03-26T01:33:12Z",
    "description": "test1",
    "enterprise_project_id": "0",
    "id": "d74e27c9-4d60-427c-a11f-21142117c433",
    "listeners": [],
    "name": "test_1",
    "project_id": "7a9941d34fc1497d8d0797429ecfd354",
    "protocols": [
      "TLSv1.2",
      "TLSv1",
      "TLSv1.3"
    ],
    "updated_at": "2021-03-26T01:33:12Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
