# ListCollectConfig

This API is used to obtain cloud service log collection configuration.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `GET /v2/{{project_id}}/collector/cloudlogs/config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --csvc
    optional    string    query    Cloud service.
  --domain_id
    optional    string    query    Account ID.
  --limit
    optional    integer    query    Number of records on each page.
  --offset
    optional    integer    query    Page number.
  --query_statistics
    optional    boolean    query    Whether to query cloud service access metrics. The default value is **True**.
  --region_id
    optional    string    query    Region ID.
  --sort_dir
    optional    string    query    Sorting order.
  --sort_key
    optional    string    query    Sorting field.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListCollectConfig/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListCollectConfig/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "csvc": "value",
    "domain_id": "value",
    "limit": 1,
    "offset": 1,
    "query_statistics": true,
    "region_id": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListCollectConfig/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  all_vendors.[N].cloud_vendor
    string    Cloud vendor ID.
  all_vendors.[N].csvc_list.[N].csvc
    string    Cloud product ID.
  all_vendors.[N].csvc_list.[N].source_list.[N].csvc_display
    string    Cloud product name.
  all_vendors.[N].csvc_list.[N].source_list.[N].csvc_help
    string    Cloud product description.
  all_vendors.[N].csvc_list.[N].source_list.[N].link
    string    URL.
  all_vendors.[N].csvc_list.[N].source_list.[N].source_display
    string    Log name.
  all_vendors.[N].csvc_list.[N].source_list.[N].source_help
    string    Log description.
  config_statistics.account_num
    number    Number of integrated accounts.
  config_statistics.daily_traffic
    number    Daily traffic, in bytes.
  config_statistics.log_num
    number    Volume of integrated logs.
  config_statistics.product_all_num
    number    Total number of cloud products.
  config_statistics.product_in_num
    number    Number of integrated cloud products.
  config_statistics.vendor_num
    number    Number of cloud vendors.
  data_list.[N].account_all_num
    number    Total number of integrated accounts.
  data_list.[N].account_successful_num
    number    Number of successfully integrated accounts.
  data_list.[N].csvc
    string    Cloud product ID.
  data_list.[N].datasets.[N].account_all_num
    number    Total number of integrated accounts.
  data_list.[N].datasets.[N].account_successful_num
    number    Number of successfully integrated accounts.
  data_list.[N].datasets.[N].accounts.[N].account_id
    string    Account ID.
  data_list.[N].datasets.[N].accounts.[N].last_log_date
    number    Last access time.
  data_list.[N].datasets.[N].accounts.[N].log_count
    string    Integration quantity in the last hour.
  data_list.[N].datasets.[N].accounts.[N].name
    string    Account name.
  data_list.[N].datasets.[N].accounts.[N].process_status
    string    Access status.
  data_list.[N].datasets.[N].accounts.[N].sink_msg
    string    Error message.
  data_list.[N].datasets.[N].alert
    boolean    Auto alert conversion.
  data_list.[N].datasets.[N].all_accounts
    boolean    Whether to access all managed accounts.
  data_list.[N].datasets.[N].allow_alert
    boolean    Whether to enable auto alert conversion.
  data_list.[N].datasets.[N].dataspace_id
    string    Data space ID.
  data_list.[N].datasets.[N].dataspace_name
    string    Data space name.
  data_list.[N].datasets.[N].enable
    string    Status.
  data_list.[N].datasets.[N].last_active_time
    number    Last active time.
  data_list.[N].datasets.[N].limit
    string    Constraints
  data_list.[N].datasets.[N].new_account_auto_access
    boolean    Auto integration for new accounts.
  data_list.[N].datasets.[N].process_status
    string    Log access status. The value can be **FAIL**, **DEFAULT**, **CREATING**, or **SUCCESS**. **FAIL**: access failed. **DEFAULT**: pending access. **CREATING**: being accessed. **SUCCESS**: access succeeded.
  data_list.[N].datasets.[N].reference.csvc_display
    string    Cloud product name.
  data_list.[N].datasets.[N].reference.csvc_help
    string    Cloud product description.
  data_list.[N].datasets.[N].reference.link
    string    URL.
  data_list.[N].datasets.[N].reference.source_display
    string    Log name.
  data_list.[N].datasets.[N].reference.source_help
    string    Log description.
  data_list.[N].datasets.[N].region_id
    string    Region.
  data_list.[N].datasets.[N].sink_msg
    string    Error message.
  data_list.[N].datasets.[N].source_id
    number    Log ID.
  data_list.[N].datasets.[N].source_name
    string    Log name.
  data_list.[N].datasets.[N].target.pipe
    string    Pipeline.
  data_list.[N].datasets.[N].target.shards
    number    Shard.
  data_list.[N].datasets.[N].target.storage_mode
    string    Storage mode.
  data_list.[N].datasets.[N].target.ttl
    number    TTL time.
  data_list.[N].datasets.[N].type
    string    Type.
  data_list.[N].datasets.[N].workspace_id
    string    Workspace ID.
  data_list.[N].last_modified_time
    number    Last update time.
  data_list.[N].log_all_num
    number    Total number of logs.
  data_list.[N].log_in_num
    number    Number of access logs.
  data_list.[N].log_in_num_last_one_hour
    number    Number of access quantity in the last hour.
  data_list.[N].process_status
    string    Status.
  data_list.[N].vendor
    string    Cloud vendor ID.
  datasets.[N].csvc
    string    Cloud service to which the data source belongs. For example, enter **hss** for server security.
  datasets.[N].enable
    string    Status. **0**: disabled; **1**: enabled.
  datasets.[N].is_region
    integer    Location information. **1**: region; **0**: global.
  datasets.[N].reference.csvc_display
    string    Cloud service description.
  datasets.[N].reference.source_display
    string    Data source description.
  datasets.[N].reference.link
    string    URL.
  datasets.[N].reference.csvc_help
    string    Cloud service help.
  datasets.[N].reference.source_help
    string    Data source help.
  datasets.[N].source_id
    integer    Data source ID.
  datasets.[N].source_name
    string    Data source name.
  datasets.[N].target
    object    Destination pipeline information.
  datasets.[N].type
    integer    Subscription type. **1**: tenant subscription; **2**: tenant industry monitoring subscription; **3**: platform industry monitoring subscription. Currently, the value is 1.
  dataspace_id
    string    Data space ID.
  dataspace_name
    string    Data space name.
  domain_id
    string    Account ID.
  lts_sets.[N].config_id
    string    Configuration ID.
  lts_sets.[N].config_name
    string    Configuration name.
  lts_sets.[N].enable
    string    Whether to enable.
  lts_sets.[N].log_group_id
    string    Log group ID.
  lts_sets.[N].log_stream_id
    string    Log stream ID.
  lts_sets.[N].log_type
    string    Log type.
  lts_sets.[N].log_types.secm_lts_.[N]
    array<string>    Type prefix.
  lts_sets.[N].lts_infos.[N].log_group_id
    string    Log group ID.
  lts_sets.[N].lts_infos.[N].log_group_name
    string    Group name.
  lts_sets.[N].lts_infos.[N].streams.[N].log_stream_id
    string    Log stream ID.
  lts_sets.[N].lts_infos.[N].streams.[N].log_stream_name
    string    Log stream name.
  lts_sets.[N].pipe_alias
    string    Pipeline alias.
  lts_sets.[N].type_prefix
    string    Type prefix.
  project_id
    string    Project ID.
  region_id
    string    Region.
  workspace_id
    string    Workspace ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "all_vendors": [
    {
      "cloud_vendor": "SYSTEM",
      "csvc_list": [
        {
          "csvc": "hss",
          "source_list": [
            {
              "csvc_display": "HSS alerts.",
              "csvc_help": "HSS server alerts.",
              "link": "hss.com",
              "source_display": "HSS",
              "source_help": "Host Security Service (HSS)"
            }
          ]
        }
      ]
    }
  ],
  "config_statistics": {
    "account_num": 100,
    "daily_traffic": 1024,
    "log_num": 10,
    "product_all_num": 8,
    "product_in_num": 4,
    "vendor_num": 2
  },
  "data_list": [
    {
      "account_all_num": 100,
      "account_successful_num": 30,
      "csvc": "HSS",
      "datasets": [
        {
          "account_all_num": 20,
          "account_successful_num": 10,
          "accounts": [
            {
              "account_id": "dd723a1e-43b4-4964-943c-e43fd1d1bef3",
              "last_log_date": 1748355708341,
              "log_count": 20,
              "name": "h30043642",
              "process_status": "FAIL",
              "sink_msg": "Failed to access"
            }
          ],
          "alert": true,
          "all_accounts": true,
          "allow_alert": true,
          "enable": "ACTIVE",
          "last_active_time": 1748355708341,
          "new_account_auto_access": true,
          "process_status": "FAIL",
          "region_id": "region_c",
          "sink_msg": "Failed to access",
          "source_id": 101,
          "source_name": "hss-alarm",
          "target": {
            "pipe": "_sec_waf_access",
            "shards": 1,
            "ttl": 180
          },
          "workspace_id": "dd723a1e-43b4-4964-943c-e43fd1d1bef3"
        }
      ],
      "last_modified_time": 1748355708341,
      "log_all_num": 20,
      "log_in_num": 30,
      "log_in_num_last_one_hour": 10000,
      "process_status": "SUCCESS",
      "vendor": "SYSTEM"
    }
  ],
  "datasets": [
    {
      "csvc": "hss",
      "enable": 1,
      "is_region": 1,
      "reference": {
        "csvc_display": "Server security.",
        "csvc_help": "Host Security Service (HSS) checks your assets and protects them from harm you may or may not have noticed, including intrusions, vulnerabilities, and unsafe settings.",
        "link": "cloud.com/xxx",
        "source_display": "HSS alarms.",
        "source_help": "HSS alarms."
      },
      "source_id": 27,
      "source_name": "hss_alarm",
      "target": {
        "pipe": "_sec_hss_alarm",
        "shards": 1,
        "ttl": 180
      },
      "type": 1
    },
    {
      "csvc": "waf",
      "enable": 1,
      "is_region": 0,
      "reference": {
        "csvc_display": "Web Application Firewall (WAF)",
        "csvc_help": "Web Application Firewall (WAF) examines all HTTP and HTTPS requests to detect and block attacks such as Structured Query Language (SQL) injections, cross-site scripting (XSS) attacks, web shells, command and code injections, file inclusion, sensitive file access, third-party application vulnerability exploits, Challenge Collapsar (CC) attacks, malicious crawlers, and cross-site request forgery (CSRF), in order to ensure web service security and stability.",
        "link": "cloud.com/xxx",
        "source_display": "WAF access logs",
        "source_help": "WAF access logs."
      },
      "source_id": 28,
      "source_name": "waf_access",
      "target": {
        "pipe": "_sec_waf_access",
        "shards": 1,
        "ttl": 180
      },
      "type": 1
    }
  ],
  "dataspace_id": "a00106ba-bede-453c-8488-b60c70bd6aed",
  "dataspace_name": "cloudlogs_2b31ed520xxxxxxebedb6e57xxxxxxxx",
  "domain_id": "0531ed520xxxxxxebedb6e57xxxxxxxx",
  "lts_sets": [
    {
      "config_name": "Test cloud service logs.",
      "enable": "ACTIVE",
      "log_group_id": "d5c78cea-7c53-467e-b17e-344f2370b8e9",
      "log_stream_id": "xxxx-cce5-46xxx89-8b8a-90d269f7db76",
      "log_type": "apig",
      "log_types": {
        "secm_lts_": [
          "apig"
        ]
      },
      "lts_infos": [
        {
          "log_group_id": "d5c78cea-7c53-467e-b17e-344f2370b8e9",
          "log_group_name": "aom-090-002",
          "streams": [
            {
              "log_stream_id": "xxxx-cce5-46xxx89-8b8a-90d269f7db76",
              "log_stream_name": "lts-xxxx-lmytest-0522-12"
            },
            {
              "log_stream_id": "7cdc28ce-xxxx-4f4b-9247-6edd42808f8a",
              "log_stream_name": "lts-topic-test001002"
            }
          ]
        },
        {
          "log_group_id": "dd723a1e-43b4-4964-943c-e43fd1d1bef3",
          "log_group_name": "lts-group-lmytest-0522-2",
          "streams": [
            {
              "log_stream_id": "xxxx-cce5-46xxx89-8b8a-90d269f7db76",
              "log_stream_name": "lts-xxxx-lmytest-0522-12"
            },
            {
              "log_stream_id": "7cdc28ce-xxxx-4f4b-9247-6edd42808f8a",
              "log_stream_name": "lts-topic-test001002"
            }
          ]
        }
      ],
      "pipe_alias": "Test.",
      "type_prefix": "secm_lts_"
    }
  ],
  "project_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx",
  "region_id": "region_c",
  "workspace_id": "c22106ba-bede-453c-8488-b60c70bd6aed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
