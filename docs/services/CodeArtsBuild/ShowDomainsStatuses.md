# ShowDomainsStatuses

查询跨租户场景下其他租户的状态

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`POST /v1/domain/domains-statuses`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_ids
    optional    string    body    **参数解释**：
    租户id集合。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsBuild ShowDomainsStatuses --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].service_name
    string    **参数解释**：
    服务名。
    **约束限制**：
    不涉及。
    **取值范围**：
    默认CodeCI。
  result.[N].domain_id
    string    **参数解释**：
    租户id。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
  result.[N].domain_name
    string    **参数解释**：
    租户名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
  result.[N].free_quota
    boolean    **参数解释**：
    freeQuota。
    **约束限制**：
    不涉及。
    **取值范围**：
    true或false。
  result.[N].free_package_quota
    boolean    **参数解释**：
    freePackageQuota。
    **约束限制**：
    不涉及。
    **取值范围**：
    true或false。
  result.[N].status
    integer    **参数解释**：
    状态。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
  result.[N].is_federation
    integer    **参数解释**：
    isFederation。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
  result.[N].is_whitelist
    integer    **参数解释**：
    白名单标识。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
  result.[N].region
    string    **参数解释**：
    地区。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
  result.[N].package_type
    string    **参数解释**：
    包类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
  result.[N].domain_type
    integer    **参数解释**：
    租户类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
  result.[N].domain_business_type
    string    **参数解释**：
    租户业务类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
  result.[N].domain_malicious_docker_args
    string    **参数解释**：
    domainMaliciousDockerArgs。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
  result.[N].allow_custom_env
    integer    **参数解释**：
    允许自定义环境数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
  result.[N].spec_threshold
    string    **参数解释**：
    默认的加速阈值注入。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
  error
    string    返回错误信息
  status
    string    返回状态信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": [
    {
      "allow_custom_env": 1,
      "domain_business_type": "NORMAL",
      "domain_id": "82a38fff58f84bb4a39566235f2c14a3",
      "domain_malicious_docker_args": null,
      "domain_name": "devcloud_codeci_02",
      "domain_type": 1,
      "free_package_quota": false,
      "free_quota": true,
      "is_federation": 0,
      "is_whitelist": 0,
      "package_type": "CODEARTS_FREE",
      "region": "cn-north-7",
      "service_name": "CodeCI",
      "spec_threshold": "[{\"spec\":\"cbhost-X86-16U64G\",\"threshold\":1000}, {\"spec\":\"cbhost-ARM-16U64G\"}]",
      "status": 1
    },
    {
      "allow_custom_env": 1,
      "domain_business_type": "NORMAL",
      "domain_id": "60021bab32fd450aa2cb89226f425e06",
      "domain_malicious_docker_args": null,
      "domain_name": "devcloud_codeci_01",
      "domain_type": 1,
      "free_package_quota": false,
      "free_quota": false,
      "is_federation": 1,
      "is_whitelist": 0,
      "package_type": "CODEARTS_BASIC",
      "region": "cn-north-7",
      "service_name": "CodeCI",
      "spec_threshold": "[{\"spec\":\"cbhost-X86-16U64G\",\"threshold\":1000}, {\"spec\":\"cbhost-ARM-16U64G\"}]",
      "status": 1
    }
  ],
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
