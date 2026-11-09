# ShowV2Agency

查询授权给AI DataLake服务的委托。用户调用该接口查询已授权给AI DataLake的委托，以及委托中具体的权限内容。此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/agencies/{{agency_name}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --agency_name
    required    string    path    **参数解释**：委托名称。
    **约束限制**：固定值ai_datalake_admin_trust。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud AIDataLake ShowV2Agency --cli-profile=profileName --agency_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agency_name
    string    **参数解释**：委托名称。
    **取值范围**：固定值ai_datalake_admin_trust。
  authorized
    boolean    **参数解释**：授权与否。如果用户的服务委托权限包含系统所需要的委托权限则返回true，否则返回false。
    **取值范围**：
      - true：已授权。
      - false：未授权。
  create_time
    string    **参数解释**：资源创建时间。
    **取值范围**：ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSZ，UTC时间。
  agency_policies.[N].policy_name
    string    **参数解释**：权限策略名称，指定授权给AI DataLake服务的权限策略。
    **取值范围**：
      - AI_DATALAKE_COMMON_POLICY：基础服务相关权限策略。
      - AI_DATALAKE_SELF_POLICY：服务自身访问权限策略，用于服务内部资源访问。
      - AI_DATALAKE_SMN_POLICY：消息通知功能相关权限策略，用来将系统通知消息转发到SMN。
      - AI_DATALAKE_LAKEFORMATION_POLICY：LakeFormation功能相关权限策略。
      - AI_DATALAKE_AOM_POLICY：AOM功能相关权限策略。
      - AI_DATALAKE_SWR_POLICY：镜像包注册功能相关权限策略。
      - AI_DATALAKE_LTS_POLICY：日志功能相关权限策略。
      - AI_DATALAKE_VPCEP_POLICY：网络打通功能相关权限策略。
      - AI_DATALAKE_DNS_POLICY：DNS相关权限策略。
      - AI_DATALAKE_OBS_POLICY：OBS相关权限策略。
      - AI_DATALAKE_VPC_POLICY：VPC相关权限策略。
      - AI_DATALAKE_DCS_POLICY：DCS相关权限策略。
      - AI_DATALAKE_DEW_POLICY：DEW相关权限策略。
  agency_policies.[N].display_name
    string    **参数解释**：权限策略名称。
    **取值范围**：支持中文字符、英文字母、数字及特殊字符，长度0~128个字符。
  agency_policies.[N].is_required
    boolean    **参数解释**：是否是必需的。
    **取值范围**：
      - true：必需。
      - false：非必需。
  agency_policies.[N].is_enable
    boolean    **参数解释**：是否已开启。只要授权过（策略存在且 effect 为 Allow），即为 true。
    **取值范围**：
      - true：已开启。
      - false：未开启。
  agency_policies.[N].description
    string    **参数解释**：策略描述。
    **取值范围**：支持中文字符、英文字母、数字及特殊字符，长度0~128个字符。
  agency_policies.[N].action_details.[N].action
    string    **参数解释**：权限操作内容。
    **取值范围**：只能由英文字母、数字、冒号及特殊字符组成，长度0~128个字符。
  agency_policies.[N].action_details.[N].action_description
    string    **参数解释**：权限操作的描述，说明该操作的具体含义。
    **取值范围**：支持中文字符、英文字母、数字及特殊字符，长度0~1024个字符。
  agency_policies.[N].create_time
    string    **参数解释**：资源创建时间。
    **取值范围**：ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSZ，UTC时间。
  agency_policies.[N].changed_action_details.[N].action
    string    **参数解释**：权限操作内容。
    **取值范围**：长度0~256个字符。
  agency_policies.[N].changed_action_details.[N].action_description
    string    **参数解释**：权限操作的描述信息。
    **取值范围**：不涉及。
  agency_policies.[N].changed_action_details.[N].change_type
    string    **参数解释**：变更类型。added 表示需要新增的权限操作。
    **取值范围**：
      - added：需要新增
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agency_name": "ai_datalake_admin_trust",
  "agency_policies": [
    {
      "action_details": [
        {
          "action": "lakeformation:instance:show",
          "action_description": "查看实例详情"
        }
      ],
      "changed_action_details": [
        {
          "action": "iam:agencies:deleteAgency",
          "action_description": "删除委托",
          "change_type": "added"
        }
      ],
      "create_time": "2025-01-10T03:37:12.000+00:00",
      "description": "使用AI DataLake过程中需要获取一些必要的权限。",
      "display_name": "AI DataLake基础权限",
      "is_enable": true,
      "is_required": false,
      "policy_name": "AI_DATALAKE_COMMON_POLICY"
    }
  ],
  "authorized": true,
  "create_time": "2025-01-10T03:37:12.000+00:00"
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
