# ShowBestPracticeOverview

This API is used to query the overview of the latest successful governance maturity check results.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/best-practice/detection-overview`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud RGC ShowBestPracticeOverview --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
