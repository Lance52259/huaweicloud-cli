# ShowBestPracticeOverview

查询最近一次成功的治理成熟度检测的总览。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/best-practice/detection-overview`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud RGC ShowBestPracticeOverview --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
