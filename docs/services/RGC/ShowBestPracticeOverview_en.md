# ShowBestPracticeOverview

This API is used to query the overview of the latest successful governance maturity check results.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/best-practice/detection-overview`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud RGC ShowBestPracticeOverview --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_score
    number    Overall governance score.
  detect_time
    string    Time when the check was completed.
  organization_account.score
    number    Score.
  organization_account.detection_count
    integer    Number of check items.
  organization_account.high_risk_count
    integer    Number of high-risk items.
  organization_account.medium_risk_count
    integer    Number of medium-risk items.
  organization_account.low_risk_count
    integer    Number of low-risk items.
  organization_account.risk_item_description.[N]
    array<string>    Risk description.
  identity_permission.score
    number    Score.
  identity_permission.detection_count
    integer    Number of check items.
  identity_permission.high_risk_count
    integer    Number of high-risk items.
  identity_permission.medium_risk_count
    integer    Number of medium-risk items.
  identity_permission.low_risk_count
    integer    Number of low-risk items.
  identity_permission.risk_item_description.[N]
    array<string>    Risk description.
  network_planning.score
    number    Score.
  network_planning.detection_count
    integer    Number of check items.
  network_planning.high_risk_count
    integer    Number of high-risk items.
  network_planning.medium_risk_count
    integer    Number of medium-risk items.
  network_planning.low_risk_count
    integer    Number of low-risk items.
  network_planning.risk_item_description.[N]
    array<string>    Risk description.
  compliance_audit.score
    number    Score.
  compliance_audit.detection_count
    integer    Number of check items.
  compliance_audit.high_risk_count
    integer    Number of high-risk items.
  compliance_audit.medium_risk_count
    integer    Number of medium-risk items.
  compliance_audit.low_risk_count
    integer    Number of low-risk items.
  compliance_audit.risk_item_description.[N]
    array<string>    Risk description.
  financial_governance.score
    number    Score.
  financial_governance.detection_count
    integer    Number of check items.
  financial_governance.high_risk_count
    integer    Number of high-risk items.
  financial_governance.medium_risk_count
    integer    Number of medium-risk items.
  financial_governance.low_risk_count
    integer    Number of low-risk items.
  financial_governance.risk_item_description.[N]
    array<string>    Risk description.
  data_boundary.score
    number    Score.
  data_boundary.detection_count
    integer    Number of check items.
  data_boundary.high_risk_count
    integer    Number of high-risk items.
  data_boundary.medium_risk_count
    integer    Number of medium-risk items.
  data_boundary.low_risk_count
    integer    Number of low-risk items.
  data_boundary.risk_item_description.[N]
    array<string>    Risk description.
  om_monitor.score
    number    Score.
  om_monitor.detection_count
    integer    Number of check items.
  om_monitor.high_risk_count
    integer    Number of high-risk items.
  om_monitor.medium_risk_count
    integer    Number of medium-risk items.
  om_monitor.low_risk_count
    integer    Number of low-risk items.
  om_monitor.risk_item_description.[N]
    array<string>    Risk description.
  security_management.score
    number    Score.
  security_management.detection_count
    integer    Number of check items.
  security_management.high_risk_count
    integer    Number of high-risk items.
  security_management.medium_risk_count
    integer    Number of medium-risk items.
  security_management.low_risk_count
    integer    Number of low-risk items.
  security_management.risk_item_description.[N]
    array<string>    Risk description.
```

## Output Examples

### Successful response example (HTTP 200)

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
### Error response example (HTTP 403)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
