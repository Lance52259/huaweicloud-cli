# ShowSecurityReportContent

This API is used to query the content of a security report.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/security-reports/{{report_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --report_id
    required    string    path    **Definition**
    Report ID. You can call the "Querying the Sending Records of a Security Report" API (**ListSecurityReportSendingRecords**) to obtain the ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --subscription_id
    required    string    query    **Definition**
    ID of the subscription to be deleted. You can obtain the ID by calling the **ListSecurityReportSubscriptions** API for querying the list of security report subscriptions.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud WAF ShowSecurityReportContent --cli-profile=profileName --project_id=value --report_id=value --subscription_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  report_id
    string    **Definition**
    Report ID, which uniquely identifies the security report to be queried.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  subscription_id
    string    **Definition**
    Subscription ID, which is associated with the security report subscription record to which the current report belongs.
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
    Report name, which is used to identify the name of the current security report.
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
    URN of the SMN topic to which the report is sent.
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
  report_content_info.overview_statistics_list_info.[N].key
    string    **Definition**
    Statistical dimension identifier; for example, **ACCESS** indicates access statistics.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.overview_statistics_list_info.[N].num
    integer    **Definition**
    Total number of records in the statistical dimension.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  report_content_info.overview_statistics_list_info.[N].top_domains.[N].num
    integer    **Definition**
    Number of records in the statistical dimension for the domain name.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  report_content_info.overview_statistics_list_info.[N].top_domains.[N].host
    string    **Definition**
    Domain name ID, including the domain name and association ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.request_statistics_info_list.[N].key
    string    **Definition**
    Statistical dimension identifier; for example, **ACCESS** indicates access statistics.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.request_statistics_info_list.[N].timeline.[N].time
    integer    **Definition**
    Timestamp (in milliseconds), which indicates the time point corresponding to the statistics.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.request_statistics_info_list.[N].timeline.[N].num
    integer    **Definition**
    Number of statistical dimensions corresponding to the time point.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  report_content_info.qps_statistics_info.average_info_list.[N].key
    string    **Definition**
    Statistical dimension identifier; for example, **ACCESS** indicates access statistics.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.qps_statistics_info.average_info_list.[N].timeline.[N].time
    integer    **Definition**
    Timestamp (in milliseconds), which indicates the time point corresponding to the statistics.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.qps_statistics_info.average_info_list.[N].timeline.[N].num
    integer    **Definition**
    Average QPS in the statistical dimension corresponding to the time point.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  report_content_info.qps_statistics_info.peak_info_list.[N].key
    string    **Definition**
    Statistical dimension identifier; for example, **ACCESS** indicates access statistics.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.qps_statistics_info.peak_info_list.[N].timeline.[N].time
    integer    **Definition**
    Timestamp (in milliseconds), which indicates the time point corresponding to the statistics.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.qps_statistics_info.peak_info_list.[N].timeline.[N].num
    integer    **Definition**
    Peak QPS in the statistical dimension corresponding to the time point.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  report_content_info.bandwidth_statistics_info.average_info_list.[N].key
    string    **Definition**
    Statistical dimension identifier; for example, **BANDWIDTH** indicates bandwidth statistics.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.bandwidth_statistics_info.average_info_list.[N].timeline.[N].time
    integer    **Definition**
    Timestamp (in milliseconds), which indicates the time point corresponding to the statistics.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.bandwidth_statistics_info.average_info_list.[N].timeline.[N].num
    integer    **Definition**
    Average bandwidth in the statistical dimension corresponding to the time point.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  report_content_info.bandwidth_statistics_info.peak_info_list.[N].key
    string    **Definition**
    Statistical dimension identifier; for example, **BANDWIDTH** indicates bandwidth statistics.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.bandwidth_statistics_info.peak_info_list.[N].timeline.[N].time
    integer    **Definition**
    Timestamp (in milliseconds), which indicates the time point corresponding to the statistics.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.bandwidth_statistics_info.peak_info_list.[N].timeline.[N].num
    integer    **Definition**
    Peak bandwidth in the statistical dimension corresponding to the time point.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  report_content_info.response_code_statistics_info.response_source_waf_info_list.[N].key
    string    **Definition**
    Response code, for example, 504 indicates that the gateway times out.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.response_code_statistics_info.response_source_waf_info_list.[N].timeline.[N].time
    integer    **Definition**
    Timestamp (in milliseconds), which indicates the time point corresponding to the statistics.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.response_code_statistics_info.response_source_waf_info_list.[N].timeline.[N].num
    integer    **Definition**
    Number of response codes returned by WAF at the time point.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  report_content_info.response_code_statistics_info.response_source_upstream_info_list.[N].key
    string    **Definition**
    Response code, for example, 504 indicates that the gateway times out.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.response_code_statistics_info.response_source_upstream_info_list.[N].timeline.[N].time
    integer    **Definition**
    Timestamp (in milliseconds), which indicates the time point corresponding to the statistics.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.response_code_statistics_info.response_source_upstream_info_list.[N].timeline.[N].num
    integer    **Definition**
    Number of response codes returned by the upstream server at the time point.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  report_content_info.attack_type_distribution_info_list.[N].key
    string    **Definition**
    Attack type ID; for example, **custom_custom** indicates attacks hit precise protection rules.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.attack_type_distribution_info_list.[N].num
    integer    **Definition**
    Total number of attacks of the attack type.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  report_content_info.top_attacked_domains_info_list.[N].key
    string    **Definition**
    Domain name ID, including the domain name and port number; for example, ***:80** indicates port 80 of all domain names.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.top_attacked_domains_info_list.[N].num
    integer    **Definition**
    Total number of attacks against the domain name.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  report_content_info.top_attacked_domains_info_list.[N].web_tag
    string    **Definition**
    Web tag of the domain name. It is used to identify the service type of the domain name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.top_attack_source_ips_info_list.[N].key
    string    **Definition**
    Attack source IP address.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.top_attack_source_ips_info_list.[N].num
    integer    **Definition**
    Total number of attacks from the IP address.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  report_content_info.top_attacked_urls_info_list.[N].key
    string    **Definition**
    Path of the attacked URL.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.top_attacked_urls_info_list.[N].num
    integer    **Definition**
    Total number of attacks against the URL.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  report_content_info.top_attacked_urls_info_list.[N].host
    string    **Definition**
    Domain name ID of the URL, for example, ***:80** indicates port 80 of all domain names.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.top_attack_source_locations_info_list.[N].key
    string    **Definition**
    Attack source geological location identifier; for example, **unknown** indicates an unknown location.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.top_attack_source_locations_info_list.[N].num
    integer    **Definition**
    Total number of attacks from the geographical location.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  report_content_info.top_abnormal_urls_info.abnormal_502_info_list.[N].key
    string    **Definition**
    URL that returns a 502 error.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.top_abnormal_urls_info.abnormal_502_info_list.[N].num
    integer    **Definition**
    Number of times that the URL returns error code 502.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  report_content_info.top_abnormal_urls_info.abnormal_502_info_list.[N].host
    string    **Definition**
    Domain name to which the URL belongs.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.top_abnormal_urls_info.abnormal_500_info_list.[N].key
    string    **Definition**
    URL that returns a 500 error.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.top_abnormal_urls_info.abnormal_500_info_list.[N].num
    integer    **Definition**
    Number of times that the URL returns error code 500.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  report_content_info.top_abnormal_urls_info.abnormal_500_info_list.[N].host
    string    **Definition**
    Domain name to which the URL belongs.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.top_abnormal_urls_info.abnormal_404_info_list.[N].key
    string    **Definition**
    URL that returns a 404 error.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  report_content_info.top_abnormal_urls_info.abnormal_404_info_list.[N].num
    integer    **Definition**
    Number of times that the URL returns a 404 error.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  report_content_info.top_abnormal_urls_info.abnormal_404_info_list.[N].host
    string    **Definition**
    Domain name to which the URL belongs.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  create_time
    integer    **Definition**
    Time when the report was created.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  stat_period.begin_time
    integer    **Definition**
    Start time, which is the start timestamp (in milliseconds) of the statistical period.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  stat_period.end_time
    integer    **Definition**
    End time, which is the end timestamp (in milliseconds) of the statistical period.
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
  "create_time": 0,
  "report_category": "report_category_32363e0f96de",
  "report_content_info": {
    "attack_type_distribution_info_list": [
      {
        "detail": [
          {
            "host": "host_151017e02999",
            "key": "key_74e22e637cd5",
            "num": 0,
            "web_tag": "web_tag_5298131e3fb0"
          }
        ],
        "key": "key_c4a4b861279a",
        "num": 0
      }
    ],
    "bandwidth_statistics_info": {
      "average_info_list": [
        {
          "key": "key_f31ef9f7d385",
          "timeline": [
            {
              "docCountItems": [
                {
                  "doc_count": 0,
                  "key": "key_06dce1d01528"
                }
              ],
              "num": 0,
              "time": 0
            }
          ]
        }
      ],
      "peak_info_list": [
        {
          "key": "key_0563497743e6",
          "timeline": [
            {
              "docCountItems": [
                {
                  "doc_count": 0,
                  "key": "key_72603c539c4d"
                }
              ],
              "num": 0,
              "time": 0
            }
          ]
        }
      ]
    },
    "overview_statistics_info_list": [
      {
        "block_num": 0,
        "key": "key_92b666f6c8dc",
        "num": 0,
        "only_log_num": 0,
        "top_domains": [
          {
            "block_num": 0,
            "host": "host_1ef4fa949d11",
            "key": "key_da49247b8cca",
            "num": 0,
            "only_log_num": 0,
            "web_tag": "web_tag_3b3c6a9fbf44"
          }
        ]
      }
    ],
    "qps_statistics_info": {
      "average_info_list": [
        {
          "key": "key_33fd41f391f5",
          "timeline": [
            {
              "docCountItems": [
                {
                  "doc_count": 0,
                  "key": "key_29fd7ed7e015"
                }
              ],
              "num": 0,
              "time": 0
            }
          ]
        }
      ],
      "peak_info_list": [
        {
          "key": "key_10a4bcf6b8a8",
          "timeline": [
            {
              "docCountItems": [
                {
                  "doc_count": 0,
                  "key": "key_177b7c412a65"
                }
              ],
              "num": 0,
              "time": 0
            }
          ]
        }
      ]
    },
    "request_statistics_info_list": [
      {
        "key": "key_76cae76a3b56",
        "timeline": [
          {
            "docCountItems": [
              {
                "doc_count": 0,
                "key": "key_4ac1464aedfe"
              }
            ],
            "num": 0,
            "time": 0
          }
        ]
      }
    ],
    "response_code_statistics_info": {
      "response_source_upstream_info_list": [
        {
          "key": "key_0e6faccaf2cb",
          "timeline": [
            {
              "docCountItems": [
                {
                  "doc_count": 0,
                  "key": "key_ec17517cdfe8"
                }
              ],
              "num": 0,
              "time": 0
            }
          ]
        }
      ],
      "response_source_waf_info_list": [
        {
          "key": "key_afaecdde75f3",
          "timeline": [
            {
              "docCountItems": [
                {
                  "doc_count": 0,
                  "key": "key_915dfac64728"
                }
              ],
              "num": 0,
              "time": 0
            }
          ]
        }
      ]
    },
    "top_attack_source_ips_info_list": [
      {
        "host": "host_c39e9c14a5cd",
        "key": "key_1387619eb925",
        "num": 0,
        "web_tag": "web_tag_28e852ff53a2"
      }
    ],
    "top_attack_source_locations_info_list": [
      {
        "host": "host_64acc5dfc073",
        "key": "key_d975ba909bad",
        "num": 0,
        "web_tag": "web_tag_b4328b370cf3"
      }
    ],
    "top_attacked_domains_info_list": [
      {
        "host": "host_a6d71051a9c6",
        "key": "key_d1d53734d6f9",
        "num": 0,
        "web_tag": "web_tag_d741b4e1d46e"
      }
    ],
    "top_attacked_urls_info_list": [
      {
        "host": "host_3b0b63fff9d0",
        "key": "key_c2001ddf0f0a",
        "num": 0,
        "web_tag": "web_tag_ba1cb5cb7c37"
      }
    ],
    "top_error_pages_info": {
      "abnormal_404_info_list": [
        {
          "host": "host_0bd67a5fd347",
          "key": "key_d7953a3bd3a3",
          "num": 0,
          "web_tag": "web_tag_0b9bca6d32e2"
        }
      ],
      "abnormal_500_info_list": [
        {
          "host": "host_23923a6c96b7",
          "key": "key_085d66f96a5b",
          "num": 0,
          "web_tag": "web_tag_d82f29614b09"
        }
      ],
      "abnormal_502_info_list": [
        {
          "host": "host_44a09504b5af",
          "key": "key_e812022da92f",
          "num": 0,
          "web_tag": "web_tag_1ee71c74db63"
        }
      ]
    }
  },
  "report_id": "report_id_42b81f0f5f10",
  "report_name": "report_name_4335e8798c8d",
  "sending_period": "sending_period_be4de312a9f3",
  "stat_period": {
    "begin_time": 0,
    "end_time": 0
  },
  "subscription_id": "subscription_id_9be3f061b9c8",
  "subscription_type": "subscription_type_9559649a4e73",
  "topic_urn": "topic_urn_55e97dc48045"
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
