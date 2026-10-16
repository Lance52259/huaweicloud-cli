# ShowSecurityReportSubscription

This API is used to query the security report subscriptions.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/security-report/subscriptions/{{subscription_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --subscription_id
    required    string    path    **Definition**
    ID of the subscription for the query. You can obtain the ID by calling the API for querying security report subscriptions.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud WAF ShowSecurityReportSubscription --cli-profile=profileName --project_id=value --subscription_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  "enterprise_project_id": "enterprise_project_id_a3689dd280f8",
  "is_all_enterprise_project": false,
  "is_report_created": false,
  "latest_create_time": 0,
  "report_category": "report_category_e7fc39714728",
  "report_content_subscription": {
    "attack_type_distribution_enable": false,
    "bandwidth_statistics_enable": false,
    "group_by_day_enable": false,
    "overview_statistics_enable": false,
    "qps_statistics_enable": false,
    "request_statistics_enable": false,
    "response_code_statistics_enable": false,
    "top_attack_source_ips_enable": false,
    "top_attack_source_locations_enable": false,
    "top_attacked_domains_enable": false,
    "top_attacked_urls_enable": false,
    "top_error_pages_enable": false
  },
  "report_id": "report_id_e091acbf3882",
  "report_name": "report_name_fb1d7ca750d9",
  "report_status": "report_status_3e4032a9b8c1",
  "sending_period": "sending_period_7bd7af9f982b",
  "stat_period": {
    "begin_time": 0,
    "end_time": 0
  },
  "subscription_id": "subscription_id_e4dc839e3374",
  "subscription_type": "subscription_type_407196b359fc",
  "template_eps_id": "template_eps_id_6ad12cb48938",
  "topic_urn": "topic_urn_3bdad7ad545b"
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
