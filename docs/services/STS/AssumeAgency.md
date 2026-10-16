# AssumeAgency

通过委托或者信任委托获取临时安全凭证，临时安全凭证可用于对云资源发起访问。

- 云服务：STS（STS）
- 接口版本：v1
- 请求方式：`POST /v5/agencies/assume`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    **参数解释**：
    临时安全凭证的security_token字段。
    
    **约束限制**：
    通过临时安全凭证调用接口时，需要提供“X-Security-Token”Http头。
    
    **取值范围**：
    不涉及。
    
    **默认取值**：
    不涉及。
  --agency_session_name
    required    string    body    **参数解释**：
    委托会话的会话名。
    
    **约束限制**：
    长度范围为[2,128]。
    
    **取值范围**：
    不涉及。
    
    **默认取值**：
    不涉及。
  --agency_urn
    required    string    body    **参数解释**：
    目标委托的URN。
    
    **约束限制**：
    长度范围为[0,1500]。
    
    **取值范围**：
    不涉及。
    
    **默认取值**：
    不涉及。
  --duration_seconds
    optional    integer    body    **参数解释**：
    获得的临时安全凭证的有效时间（单位：秒）。
    
    **约束限制**：
    请注意，该时间需要小于委托本身设置的最大会话持续时间，同时在携带X-Security-Token的Header头时该时间不能超过3600秒。
    
    **取值范围**：
    取值范围为[900,43200]。
    
    **默认取值**：
    默认值为3600。
  --external_id
    optional    string    body    **参数解释**：
    外部ID，防止混淆代理人问题。
    
    **约束限制**：
    长度范围为[2,1224]。
    
    **取值范围**：
    不涉及。
    
    **默认取值**：
    不涉及。
  --policy
    optional    string    body    **参数解释**：
    自定义策略，限制本次会话获得的临时安全凭证的权限范围不会超过该自定义策略指定的权限。
    
    **约束限制**：
    本次会话获得的临时安全凭证的权限范围不会超过该自定义策略指定的权限。
    长度范围为[2,2048]。
    
    **取值范围**：
    不涉及。
    
    **默认取值**：
    不涉及。
  --policy_ids.[N]
    optional    array<string>    body    **参数解释**：
    预置策略列表，限制本次会话获得的临时安全凭证的权限范围不会超过该预置策略指定的权限。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    不涉及。
    
    **默认取值**：
    不涉及。
  --serial_number
    optional    string    body    **参数解释**：
    调用者绑定的MFA设备的序列号。
    
    **约束限制**：
    长度范围为[9,256]。
    
    **取值范围**：
    不涉及。
    
    **默认取值**：
    不涉及。
  --source_identity
    optional    string    body    **参数解释**：
    调用链里最初调用者所声明的身份。
    
    **约束限制**：
    长度范围为[2,64]。
    
    **取值范围**：
    不涉及。
    
    **默认取值**：
    不涉及。
  --tags.[N].key
    optional    string    body    **参数解释**：
    标签键。
    
    **约束限制**：
    长度范围为[1,128]。
    
    **取值范围**：
    不涉及。
    
    **默认取值**：
    不涉及。
  --tags.[N].value
    optional    string    body    **参数解释**：
    标签值。
    
    **约束限制**：
    长度范围为[0,255]。
    
    **取值范围**：
    取值可以为空字符串，不可以为null。
    
    **默认取值**：
    不涉及。
  --token_code
    optional    string    body    **参数解释**：
    调用者绑定的MFA设备上的6位数字码。
    
    **约束限制**：
    长度范围为[6,6]。
    
    **取值范围**：
    不涉及。
    
    **默认取值**：
    不涉及。
  --transitive_tag_keys.[N]
    optional    array<string>    body    **参数解释**：
    随着临时安全凭证调用链持续透传的标签键列表。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    不涉及。
    
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud STS AssumeAgency --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud STS AssumeAgency --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency_session_name": "value",
    "agency_urn": "value",
    "duration_seconds": 1,
    "external_id": "value",
    "policy": "value",
    "policy_ids": [
      {}
    ],
    "serial_number": "value",
    "source_identity": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "token_code": "value",
    "transitive_tag_keys": [
      {}
    ]
  }
}
```

```bash
hcloud STS AssumeAgency --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "assumed_agency": {
    "id": "{agency_id}:{agency_session_name}",
    "urn": "sts::{domain_id}::assumed-agency:{agency_name}/{agency_session_name}"
  },
  "credentials": {
    "access_key_id": "HSTANO...XBS55JLJ3",
    "expiration": "2022-09-07T03:27:51.158Z",
    "secret_access_key": "EoWCQrr...SCcw4Whkt2aXKWAr",
    "security_token": "hQpjbi1XXXXXX...XXXXXKbhBbA0TQ=="
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
