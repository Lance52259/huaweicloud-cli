# UpdateSecurityReportSubscription

This API is used to modify a security report subscription.

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/waf/security-report/subscriptions/{{subscription_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --subscription_id
    required    string    path    **Definition**
    ID of the subscription to be deleted. You can obtain the ID by calling the API for querying security report subscriptions.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --report_category
    required    string    body    **Definition**
    Report type you want to subscribe to; for example, **daily_report** indicates the daily security report.
    **Constraints**
    N/A
    **Range**
    - **daily_report**: daily report
    - **weekly_report**: weekly report
    - **monthly_report**: monthly report
    - **custom_report**: custom report
    
    **Default Value**
    N/A
  --report_name
    required    string    body    **Definition**
    Name of the report you want to subscribe to.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --sending_period
    required    string    body    **Definition**
    Preset time frame for sending the report. For example, **morning** indicates the security report will be sent in the morning.
    **Constraints**
    N/A
    **Range**
    - **morning**: 00:00 to 06:00
    - **noon**: 06:00 to 12:00
    - **afternoon**: 12:00 to 18:00
    - **evening**: 12:00 to 18:00
    
    **Default Value**
    N/A
  --subscription_type
    required    string    body    **Definition**
    The subscription method of receiving the security report. For example, **silent** indicates silent subscription.
    **Constraints**
    N/A
    **Range**
    - **smn_topic**: message topic
    - **silent**: silent
    - **message_center**: message center
    
    **Default Value**
    N/A
  --console_url_prefix
    optional    string    body    **Definition**
    URL prefix of the console, which is used to generate the console access link of the related resources in the report.
    **Format**
    The value must be a valid URL starting with **http://** or **https://**.
    **Constraints**
    Only the domain name and path of the Huawei Cloud console are supported.
    **Default Value**
    https://console.huaweicloud.com/console/
  --display_name
    optional    string    body    **Definition**
    Display name of the topic.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --report_content_subscription.attack_type_distribution_enable
    optional    boolean    body    **Definition**
    Whether to enable the attack type distribution statistics (**true**: enabled; **false**: disabled).
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true"
  --report_content_subscription.bandwidth_statistics_enable
    optional    boolean    body    **Definition**
    Whether to enable the bandwidth statistics (**true**: enabled; **false**: disabled).
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true"
  --report_content_subscription.group_by_day_enable
    optional    boolean    body    **Definition**
    Whether to enable the daily statistics (**true**: enabled; **false**: disabled).
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true"
  --report_content_subscription.overview_statistics_enable
    optional    boolean    body    **Definition**
    Whether to enable the daily statistics (**true**: enabled; **false**: disabled).
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true"
  --report_content_subscription.qps_statistics_enable
    optional    boolean    body    **Definition**
    Whether to enable the QPS statistics (**true**: enabled; **false**: disabled).
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true"
  --report_content_subscription.request_statistics_enable
    optional    boolean    body    **Definition**
    Whether to enable the request count statistics (**true**: enabled; **false**: disabled).
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true"
  --report_content_subscription.response_code_statistics_enable
    optional    boolean    body    **Definition**
    Whether to enable the response code statistics (**true**: enabled; **false**: disabled).
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true"
  --report_content_subscription.top_attack_source_ips_enable
    optional    boolean    body    **Definition**
    Whether to enable the top attacked source IP address statistics (**true**: enabled; **false**: disabled).
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true"
  --report_content_subscription.top_attack_source_locations_enable
    optional    boolean    body    **Definition**
    Whether to enable the top attacked source geographical location statistics (**true**: enabled; **false**: disabled).
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true"
  --report_content_subscription.top_attacked_domains_enable
    optional    boolean    body    **Definition**
    Whether to enable the top attacked domain name statistics (**true**: enabled; **false**: disabled).
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true"
  --report_content_subscription.top_attacked_urls_enable
    optional    boolean    body    **Definition**
    Whether to enable the top attacked URL statistics (**true**: enabled; **false**: disabled).
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true"
  --report_content_subscription.top_error_pages_enable
    optional    boolean    body    **Definition**
    Whether to enable the top error page statistics (**true**: enabled; **false**: disabled).
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true
  --report_status
    optional    string    body    **Definition**
    Report enabling status.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --stat_period.begin_time
    optional    integer    body    **Definition**
    Start time of the statistical period (millisecond-level timestamp).
    **Format**
    The value must comply with the Unix timestamp specifications and be accurate to milliseconds.
    **Range**
    The timestamp range must be from 1970-01-01 00:00:00 UTC to the present.
  --stat_period.end_time
    optional    integer    body    **Definition**
    End time of the statistical period (millisecond-level timestamp).
    **Format**
    The value must comply with the Unix timestamp specifications and be accurate to milliseconds.
    **Range**
    The value must be greater than **begin_time** and be a timestamp from 1970-01-01 00:00:00 UTC to now.
  --topic_urn
    optional    string    body    **Definition**
    URN of the SMN topic to which the report is sent. This parameter is required if security reports are received through message topics.
    To query the available topics, you can call the **CloudLogService** API used for querying SMN topics and find the topics in the **topic_urn** field in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF UpdateSecurityReportSubscription --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF UpdateSecurityReportSubscription --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "console_url_prefix": "https://console.huaweicloud.com/console/",
    "display_name": "test",
    "report_category": "daily_report",
    "report_content_subscription": {
      "attack_type_distribution_enable": true,
      "bandwidth_statistics_enable": true,
      "group_by_day_enable": true,
      "overview_statistics_enable": true,
      "qps_statistics_enable": true,
      "request_statistics_enable": true,
      "response_code_statistics_enable": true,
      "top_attack_source_ips_enable": true,
      "top_attack_source_locations_enable": true,
      "top_attacked_domains_enable": true,
      "top_attacked_urls_enable": true,
      "top_error_pages_enable": true
    },
    "report_name": "Security Daily-CN North-4-Service A",
    "report_status": "string",
    "sending_period": "morning",
    "stat_period": {
      "begin_time": 11111,
      "end_time": 222222
    },
    "subscription_type": "slient",
    "topic_urn": "urn:smn:cn-north-4:0456cf04d6f64725ab02ed5bd2efdfa4:test"
  },
  "path": {
    "project_id": "value",
    "subscription_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF UpdateSecurityReportSubscription --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  subscription_id
    string    **Definition**
    Subscription ID, which uniquely identifies the current security report subscription.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  sending_period
    string    **Definition**
    Preset time frame for sending the report. For example, **morning** indicates the security report will be sent in the morning.
    **Constraints**
    N/A
    **Range**
    - **morning**: 00:00 to 06:00
    - **noon**: 06:00 to 12:00
    - **afternoon**: 12:00 to 18:00
    - **evening**: 12:00 to 18:00
    
    **Default Value**
    N/A
  report_name
    string    **Definition**
    Report name, which is the name of the security report to be subscribed to.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_category
    string    **Definition**
    Report type you want to subscribe to; for example, **daily_report** indicates the daily security report.
    **Constraints**
    N/A
    **Range**
    - **daily_report**: daily report
    - **weekly_report**: weekly report
    - **monthly_report**: monthly report
    - **custom_report**: custom report
    
    **Default Value**
    N/A
  topic_urn
    string    **Definition**
    This parameter is required if security reports are received through message topics.
    To query the available topics, you can call the **CloudLogService** API used for querying SMN topics and find the topics in the **topic_urn** field in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  subscription_type
    string    **Definition**
    The subscription method of receiving the security report. For example, **silent** indicates silent subscription.
    **Constraints**
    N/A
    **Range**
    - **smn_topic**: message topic
    - **silent**: silent
    - **message_center**: message center
    
    **Default Value**
    N/A
  report_content_subscription.overview_statistics_enable
    boolean    **Definition**
    Whether to enable the overview statistics (**true**: yes; **false**: no).
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true
  report_content_subscription.group_by_day_enable
    boolean    **Definition**
    Whether to enable the daily statistics (**true**: enabled; **false**: disabled).
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true
  report_content_subscription.request_statistics_enable
    boolean    **Definition**
    Whether to enable the request count statistics (**true**: enabled; **false**: disabled).
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true
  report_content_subscription.qps_statistics_enable
    boolean    **Definition**
    Whether to enable the QPS statistics (**true**: enabled; **false**: disabled).
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true
  report_content_subscription.bandwidth_statistics_enable
    boolean    **Definition**
    Whether to enable the bandwidth statistics (**true**: enabled; **false**: disabled).
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true
  report_content_subscription.response_code_statistics_enable
    boolean    **Definition**
    Whether to enable the response code statistics (**true**: enabled; **false**: disabled).
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true
  report_content_subscription.attack_type_distribution_enable
    boolean    **Definition**
    Whether to enable the attack type distribution statistics (**true**: enabled; **false**: disabled).
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true
  report_content_subscription.top_attacked_domains_enable
    boolean    **Definition**
    Whether to enable the top attacked domain name statistics (**true**: enabled; **false**: disabled).
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true
  report_content_subscription.top_attack_source_ips_enable
    boolean    **Definition**
    Whether to enable the top attacked source IP address statistics (**true**: enabled; **false**: disabled).
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true
  report_content_subscription.top_attacked_urls_enable
    boolean    **Definition**
    Whether to enable the top attacked URL statistics (**true**: enabled; **false**: disabled).
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true
  report_content_subscription.top_attack_source_locations_enable
    boolean    **Definition**
    Whether to enable the top attacked source geographical location statistics (**true**: enabled; **false**: disabled).
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true
  report_content_subscription.top_abnormal_urls_enable
    boolean    **Definition**
    Whether to enable the top abnormal URL statistics (**true**: enabled; **false**: disabled).
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    true
  stat_period.begin_time
    integer    **Definition**
    Start time, which is the start timestamp (in milliseconds) of the subscription report statistics period.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  stat_period.end_time
    integer    **Definition**
    End time, which is the end timestamp (in milliseconds) of the subscription report statistics period.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  is_all_enterprise_project
    boolean    **Definition**
    Whether the subscription is applicable to all enterprise projects of the current tenant. (**true**: yes; **false**: no).
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    false
  enterprise_project_id
    string    **Definition**
    Enterprise project ID, which uniquely identifies the enterprise project associated with the subscription. This parameter is valid only when **is_all_enterprise_project** is set to **false**.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "subscription_id": "ae8ee8e1bd9c4ec88dc02c5e8a72c9b7"
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
