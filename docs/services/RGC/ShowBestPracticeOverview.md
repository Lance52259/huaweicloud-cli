# ShowBestPracticeOverview

查询最近一次成功的治理成熟度检测的总览。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/best-practice/detection-overview`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
```

## 请求示例

```bash
hcloud RGC ShowBestPracticeOverview --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_score
    number    总分数
  detect_time
    string    检测完成时间
  organization_account.score
    number    分数
  organization_account.detection_count
    integer    检测项个数
  organization_account.high_risk_count
    integer    高风险项个数
  organization_account.medium_risk_count
    integer    中风险项个数
  organization_account.low_risk_count
    integer    低风险项个数
  organization_account.risk_item_description.[N]
    array<string>    风险描述
  identity_permission.score
    number    分数
  identity_permission.detection_count
    integer    检测项个数
  identity_permission.high_risk_count
    integer    高风险项个数
  identity_permission.medium_risk_count
    integer    中风险项个数
  identity_permission.low_risk_count
    integer    低风险项个数
  identity_permission.risk_item_description.[N]
    array<string>    风险描述
  network_planning.score
    number    分数
  network_planning.detection_count
    integer    检测项个数
  network_planning.high_risk_count
    integer    高风险项个数
  network_planning.medium_risk_count
    integer    中风险项个数
  network_planning.low_risk_count
    integer    低风险项个数
  network_planning.risk_item_description.[N]
    array<string>    风险描述
  compliance_audit.score
    number    分数
  compliance_audit.detection_count
    integer    检测项个数
  compliance_audit.high_risk_count
    integer    高风险项个数
  compliance_audit.medium_risk_count
    integer    中风险项个数
  compliance_audit.low_risk_count
    integer    低风险项个数
  compliance_audit.risk_item_description.[N]
    array<string>    风险描述
  financial_governance.score
    number    分数
  financial_governance.detection_count
    integer    检测项个数
  financial_governance.high_risk_count
    integer    高风险项个数
  financial_governance.medium_risk_count
    integer    中风险项个数
  financial_governance.low_risk_count
    integer    低风险项个数
  financial_governance.risk_item_description.[N]
    array<string>    风险描述
  data_boundary.score
    number    分数
  data_boundary.detection_count
    integer    检测项个数
  data_boundary.high_risk_count
    integer    高风险项个数
  data_boundary.medium_risk_count
    integer    中风险项个数
  data_boundary.low_risk_count
    integer    低风险项个数
  data_boundary.risk_item_description.[N]
    array<string>    风险描述
  om_monitor.score
    number    分数
  om_monitor.detection_count
    integer    检测项个数
  om_monitor.high_risk_count
    integer    高风险项个数
  om_monitor.medium_risk_count
    integer    中风险项个数
  om_monitor.low_risk_count
    integer    低风险项个数
  om_monitor.risk_item_description.[N]
    array<string>    风险描述
  security_management.score
    number    分数
  security_management.detection_count
    integer    检测项个数
  security_management.high_risk_count
    integer    高风险项个数
  security_management.medium_risk_count
    integer    中风险项个数
  security_management.low_risk_count
    integer    低风险项个数
  security_management.risk_item_description.[N]
    array<string>    风险描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "compliance_audit": [
    {
      "detection_count": 0,
      "high_risk_count": 0,
      "low_risk_count": 0,
      "medium_risk_count": 0,
      "risk_item_description": [],
      "score": 50
    }
  ],
  "data_boundary": [
    {
      "detection_count": 0,
      "high_risk_count": 0,
      "low_risk_count": 0,
      "medium_risk_count": 0,
      "risk_item_description": [],
      "score": 50
    }
  ],
  "detect_time": "string",
  "financial_governance": [
    {
      "detection_count": 0,
      "high_risk_count": 0,
      "low_risk_count": 0,
      "medium_risk_count": 0,
      "risk_item_description": [],
      "score": 50
    }
  ],
  "identity_permission": [
    {
      "detection_count": 0,
      "high_risk_count": 0,
      "low_risk_count": 0,
      "medium_risk_count": 0,
      "risk_item_description": [],
      "score": 50
    }
  ],
  "network_planning": [
    {
      "detection_count": 0,
      "high_risk_count": 0,
      "low_risk_count": 0,
      "medium_risk_count": 0,
      "risk_item_description": [],
      "score": 50
    }
  ],
  "om_monitor": [
    {
      "detection_count": 0,
      "high_risk_count": 0,
      "low_risk_count": 0,
      "medium_risk_count": 0,
      "risk_item_description": [],
      "score": 50
    }
  ],
  "organization_account": [
    {
      "detection_count": 0,
      "high_risk_count": 0,
      "low_risk_count": 0,
      "medium_risk_count": 0,
      "risk_item_description": [],
      "score": 50
    }
  ],
  "security_management": [
    {
      "detection_count": 0,
      "high_risk_count": 0,
      "low_risk_count": 0,
      "medium_risk_count": 0,
      "risk_item_description": [],
      "score": 50
    }
  ],
  "total_score": 50
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
