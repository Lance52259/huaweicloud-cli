# ListV2AgreementRule

查询系统内置的租户协议内容列表，用户可从中了解协议名称、版本等信息。该接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/agreement/rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
```

## 请求示例

```bash
hcloud AIDataLake ListV2AgreementRule --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agreement_rules.[N].agreement_name
    string    **参数解释**：协议名称。
    **取值范围**：长度为1~128的英文字母、数字、下划线和中划线的组合。
  agreement_rules.[N].display_name
    string    **参数解释**：协议展示名称。
    **取值范围**：由中文字符、英文字母、数字及特殊字符组成，长度不超过512个字符。
  agreement_rules.[N].version
    string    **参数解释**：协议版本，例如v1.0.0。
    **取值范围**：长度为1~128的英文字母、数字、下划线、中划线和小数点的组合。
  agreement_rules.[N].url
    string    **参数解释**：协议链接。
    **取值范围**：符合URL格式规范，由英文字母、数字及URL合法特殊字符组成，长度不超过2000个字符。
  total
    integer    **参数解释**：系统协议总数。
    **取值范围**：0~1000。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agreement_rules": [
    {
      "agreement_name": "service_name",
      "display_name": "service name",
      "url": "https://service/v1",
      "version": "v1"
    }
  ],
  "total": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.00010151",
  "error_msg": "Parameter value is invalid.",
  "solution_msg": "Please input valid parameter value."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AIDataLake.00010009",
  "error_msg": "No resources found.",
  "solution_msg": "Ensure the requested resource exists and the parameters are correct."
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred",
  "solution_msg": "Try again later. If the problem persists, contact technical support."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AIDataLake.01010001",
  "error_msg": "Internal system error",
  "solution_msg": "Contact operations for analysis."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
