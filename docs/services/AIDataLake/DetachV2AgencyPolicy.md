# DetachV2AgencyPolicy

为委托移除关联策略。此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`DELETE /v2/agencies/{{agency_name}}/policies/{{policy_name}}`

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
  --policy_name
    required    string    path    **参数解释**：权限策略名称，使用AI DataLake的功能，需要授权一些权限策略。
    **约束限制**：不支持移除必选策略。
    **取值范围**：
      - AI_DATALAKE_SMN_POLICY：消息通知功能相关权限策略，用来将系统通知消息转发到SMN。
      - AI_DATALAKE_AOM_POLICY：AOM功能相关权限策略。
      - AI_DATALAKE_SWR_POLICY：镜像包注册功能相关权限策略。
      - AI_DATALAKE_VPCEP_POLICY：网络打通功能相关权限策略。
      - AI_DATALAKE_DNS_POLICY：DNS相关权限策略。
      - AI_DATALAKE_OBS_POLICY：OBS相关权限策略。
      - AI_DATALAKE_VPC_POLICY：VPC相关权限策略。
      - AI_DATALAKE_DCS_POLICY：DCS相关权限策略。
      - AI_DATALAKE_DEW_POLICY：DEW相关权限策略。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud AIDataLake DetachV2AgencyPolicy --cli-profile=profileName --agency_name=value --policy_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
