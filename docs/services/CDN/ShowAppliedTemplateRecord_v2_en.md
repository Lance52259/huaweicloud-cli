# ShowAppliedTemplateRecord

Querying Application Records of a Domain Name Template.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/configuration/tml-apply-records`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    **Definition**
    Number of application records on each page.
    **Constraints**
    N/A
    **Range**
    1 to 10,000.
    **Default Value**
    30
  --offset
    optional    integer    query    **Definition**
    Page number to be queried.
    **Constraints**
    N/A
    **Range**
    0 to 65,535.
    **Default Value**
    0
  --operator_id
    optional    string    query    **Definition**
    Template application record ID, which can be obtained using this API.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --tml_id
    optional    string    query    **Definition**
    Domain name template ID, which can be obtained by calling the API for listing domain name templates.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --tml_name
    optional    string    query    **Definition**
    Domain name template name.
    **Constraints**
    N/A
    **Range**
    - Enter 1 to 100 characters.
    - Use only letters, digits, underscores (_), and hyphens (-).
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN ShowAppliedTemplateRecord/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ShowAppliedTemplateRecord/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 10,
    "offset": 0,
    "operator_id": "baf0a4e5118c41aea9dde6979ddf467b",
    "tml_id": "d7477d43ab704d0e91a818e906bc9899",
    "tml_name": "tml_name"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN ShowAppliedTemplateRecord/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Definition**
    Total number of domain name templates.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  elements.[N].status
    string    **Definition**
    Template application result.
    **Constraints**
    N/A
    **Range**
    - success: The template is applied.
    - fail: The template fails to be applied.
    
    **Default Value**
    N/A
  elements.[N].operator_id
    string    **Definition**
    Application record ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  elements.[N].tml_name
    string    **Definition**
    Domain name template name.
    **Constraints**
    N/A
    **Range**
    - Enter 1 to 100 characters.
    - Use only letters, digits, underscores (_), and hyphens (-).
    
    **Default Value**
    N/A
  elements.[N].remark
    string    **Definition**
    Domain name template description.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  elements.[N].tml_id
    string    **Definition**
    Domain name template ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  elements.[N].apply_time
    integer    **Definition**
    Time when the domain name template is applied.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  elements.[N].type
    integer    **Definition**
    Domain name template type.
    **Constraints**
    N/A
    **Range**
    - 1: system-preset.
    - 2: tenant-defined.
    
    **Default Value**
    N/A
  elements.[N].account_id
    string    **Definition**
    Account ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  elements.[N].resources.[N].status
    string    **Definition**
    Application status (for a domain name).
    **Constraints**
    N/A
    **Range**
    - success: The template is applied.
    - fail: The template fails to be applied.
    
    **Default Value**
    N/A
  elements.[N].resources.[N].domain_name
    string    **Definition**
    Domain name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  elements.[N].resources.[N].error_msg
    string    **Definition**
    Error message.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  elements.[N].configs.http_response_header.[N].name
    string    HTTP response header. Possible values: **Content-Disposition**, **Content-Language**, **Access-Control-Allow-Origin**, **Access-Control-Allow-Methods**, **Access-Control-Max-Age**, **Access-Control-Expose-Headers**, or custom headers. A header contains 1 to 100 characters, including letters, digits, and hyphens (-), and starts with a letter.
  elements.[N].configs.http_response_header.[N].value
    string    Value of the HTTP response header. A value contains 1 to 256 characters, including letters, digits, and special characters (.-_*#!%&+|^~'"/:;,=@?).
  elements.[N].configs.http_response_header.[N].action
    string    Operation type of the HTTP response header. The value can be **set** or **delete**.
  elements.[N].configs.cache_rules.[N].match_type
    string    Match type.
    - **all**: all files.
    - **file_extension**: file name extension.
    - **catalog**: directory.
    - **full_path**: full path.
    - **home_page**: homepage.
      > This parameter is optional when a single cache rule is configured. The default value is **all**.
      > This parameter is mandatory when multiple cache rules are configured.
  elements.[N].configs.cache_rules.[N].match_value
    string    Cache content based on the cache rule. If **match_type** is set to **all**, this parameter is left blank. If **match_type** is set to **file_extension**, the value of this parameter is a list of file types. A file type starts with a period (.). File types are separated by commas (,), for example, **.jpg,.zip,.exe**. Up to 20 file types are supported. If **match_type** is set to **catalog**, the value of this parameter is a list of directories. A directory starts with a slash (/). Directories are separated by commas (,), for example, **/test/folder01,/test/folder02**. Up to 20 directories are supported. If **match_type** is set to **full_path**, the value of this parameter is a full path. A full path starts with a slash (/). Wildcard characters (\*) are supported, for example, **/test/index.html,/test/\*.jpg**. When **match_type** is set to **home_page**, this parameter is left blank.
  elements.[N].configs.cache_rules.[N].ttl
    integer    Cache TTL. The maximum cache age is 365 days.
     > The default value is **0**.
  elements.[N].configs.cache_rules.[N].ttl_unit
    string    Unit of the cache age. **s**: second; **m**: minute; **h**: hour; **d**: day.
  elements.[N].configs.cache_rules.[N].priority
    integer    Priority of this rule. The default value is **1**. A larger value indicates a higher priority. The value ranges from 1 to 100. The priority of a rule must be unique.
  elements.[N].configs.cache_rules.[N].follow_origin
    string    Origin cache control status. Possible values: **on** (enabled) and **off** (disabled). 
     > The default value is **off**.
  elements.[N].configs.cache_rules.[N].force_cache
    string    Forcible cache, which specifies whether CDN PoPs ignore the **no-cache**, **private**, and **no-store** fields in the **Cache-Control** response header of the origin server. By default, this function is disabled. Forcible cache is used together with cache TTL source. For details about the restrictions and configuration effect, see section "PoP Cache Rules" in the *User Guide* of CDN. **on**: enabled. **off**: disabled.
  elements.[N].configs.cache_rules.[N].url_parameter_type
    string    URL parameters.
    - **del_params**: Ignore specific URL parameters.
    - **reserve_params**: Retain specific URL parameters.
    - **ignore_url_params**: Ignore all URL parameters.
    - **full_url**: Retain all URL parameters.
      > The default value is **full_url**.
  elements.[N].configs.cache_rules.[N].url_parameter_value
    string    URL parameter values, which are separated by commas (,). Up to 10 values can be set. 
     > This parameter is mandatory when **url_parameter_type** is set to **del_params** or **reserve_params**.
  elements.[N].configs.origin_follow302_status
    string    **Definition**
    Whether to enable redirect from origin. If the origin server uses 301/302 redirection, CDN PoPs redirect to the address specified in a 301/302 response, cache the resource, and return it to the user.
    **Constraints**
    N/A
    **Range**
    - on: enabled.
    - off: disabled.
    
    **Default Value**
    N/A
  elements.[N].configs.compress.status
    string    Whether smart compression is enabled. (**on**: enabled; **off**: disabled).
  elements.[N].configs.compress.type
    string    Smart compression type. (**gzip**: gzip; **br**: Brotli).
  elements.[N].configs.compress.file_type
    string    Formats of files to compress. Enter up to 200 characters.
    Use commas (,) to separate formats. Each format contains up to 50 characters.
    The default value is **.js,.html,.css,.xml,.json,.shtml,.htm** when smart compression is used for the first time. When this function is used again and this value is left empty, the result of the previous setting is used.
  elements.[N].configs.compress.compress_min_length
    integer    Minimum size of files to be compressed.
  elements.[N].configs.compress.compress_max_length
    integer    Maximum size of files to be compressed.
  elements.[N].configs.origin_range_status
    string    **Definition**
    Range requests for origin pull. A range request allows the origin server to send data of a specific range to a CDN PoP based on the range information in the HTTP request header.
    **Constraints**
    To enable range requests for origin pull, the origin server must support range requests, that is, requests with the Range field in the headers. Otherwise, origin pull may fail.
    **Range**
    - on: enabled.
    - off: disabled.
    
    **Default Value**
    N/A
  elements.[N].configs.ip_filter.type
    string    IP ACL type. **off**: Disable the IP ACL. **black**: IP address blacklist. **white**: IP address whitelist.
  elements.[N].configs.ip_filter.value
    string    IP address blacklist or whitelist. This parameter is optional when **type** is set to **off**. A list contains up to 500 IP addresses and subnets, which are separated by commas (,). IPv6 addresses are supported. Duplicate IP addresses and IP address segments will be removed. Addresses with wildcard characters are not supported, for example, 192.168.0.*.
  elements.[N].configs.referer.type
    string    Referer validation type. **off**: Disable referer validation. **black**: referer blacklist. **white**: referer whitelist.
  elements.[N].configs.referer.value
    string    Domain names or IP addresses, which are separated by commas (,). Wildcard domain names and domain names with port numbers are supported. Enter up to 500 domain names and IP addresses. The port number ranges from 1 to 65535.
  elements.[N].configs.referer.include_empty
    boolean    Whether a blank referer is included. A referer blacklist including blank referers indicates that requests without any referers are not allowed to access. A referer whitelist including blank referers indicates that requests without any referers are allowed to access. Default value: **false**.
  elements.[N].configs.user_agent_filter.type
    string    User-Agent blacklist or whitelist type.
    **off**: The User-Agent blacklist and whitelist is disabled.
    **black**: User-Agent blacklist.
    **white**: User-Agent whitelist.
  elements.[N].configs.user_agent_filter.value
    string    User-Agent blacklist or whitelist. This parameter is optional when **type** is set to **off**. Up to 50 rules can be configured. A single rule contains up to 100 characters. Rules are separated by comma (,).
  elements.[N].configs.user_agent_filter.include_empty
    boolean    Whether empty user agents are included. A User-Agent blacklist including empty user agents indicates that requests without a user agent are rejected. A User-Agent whitelist including empty user agents indicates that requests without a user agent are accepted. Possible values: **true** (included) and **false** (excluded). The default value is **false** for a blacklist and **true** for a whitelist.
  elements.[N].configs.user_agent_filter.ua_list.[N]
    array<string>    User-Agent blacklist or whitelist. This parameter is optional when **type** is set to **off**. Up to 10 rules can be configured. A rule contains up to 100 characters. When **ua_list** and **value** are both set, **ua_list** is used.
  elements.[N].configs.flow_limit_strategy.[N].strategy_type
    string    **Definition**
    Measurement type.
    **Constraints**
    N/A
    **Range**
    - instant: instantaneous usage.
    - hour: hourly cumulative usage.
    - daily cumulative usage.
    
    **Default Value**
    N/A
  elements.[N].configs.flow_limit_strategy.[N].item_type
    string    **Definition**
    Usage cap type.
    **Constraints**
    N/A
    **Range**
    - bandwidth: bandwidth cap, in bit/s.
    - traffic: traffic cap, in byte.
    
    **Default Value**
    N/A
  elements.[N].configs.flow_limit_strategy.[N].limit_value
    integer    **Definition**
    Usage cap. When the usage of a domain name reaches this cap, CDN will be disabled for it.
    **Constraints**
    N/A
    **Range**
    The value must be a positive integer.
    **Default Value**
    N/A
  elements.[N].configs.flow_limit_strategy.[N].alarm_percent_threshold
    integer    **Definition**
    Usage alarm threshold. When the domain name usage reaches this threshold, an alarm is sent.
    **Constraints**
    N/A
    **Range**
    10 to 90.
    **Default Value**
    N/A
  elements.[N].configs.flow_limit_strategy.[N].ban_time
    integer    **Definition**
    Capping period.
    **Constraints**
    Setting ban_time to 0 indicates that the domain name is not automatically unblocked. You need to manually unblock it.
    **Range**
    - 0: Block the domain name until you manually unblock it.
    - 60: 60 minutes (1 hour).
    - 720: 720 minutes (12 hours).
    - 1440: 1,440 minutes (24 hours).
    - 4320: 4,320 minutes (3 days).
    
    **Default Value**
    0
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "elements": [
    {
      "account_id": "example****************accountid",
      "apply_time": 1700000000000,
      "configs": {
        "http_response_header": [
          {
            "action": "set",
            "name": "Content-Disposition",
            "value": "example"
          }
        ]
      },
      "operator_id": "example********************tmlid",
      "resources": [
        {
          "domain_name": "www.example.com",
          "error_msg": "",
          "status": "success"
        }
      ],
      "status": "success",
      "tml_id": "example********************tmlid",
      "tml_name": "example",
      "type": 2
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
