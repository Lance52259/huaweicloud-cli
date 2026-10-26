# UpdateDomainTemplate

Modifying a Domain Name Template.

- Service: CDN (CDN)
- API Version: v2
- Request: `PUT /v1.0/cdn/configuration/templates/{{tml_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --tml_id
    required    string    path    **Definition**
    Domain name template ID, which can be obtained by calling the API for listing domain name templates.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --tml_name
    required    string    body    **Definition**
    Domain name template name.
    **Constraints**
    N/A
    **Range**
    - Enter 1 to 100 characters.
    - Use only letters, digits, underscores (_), and hyphens (-).
    
    **Default Value**
    N/A
  --configs.cache_rules.[N].follow_origin
    optional    string    body    Origin cache control status. Possible values: **on** (enabled) and **off** (disabled). 
     > The default value is **off**.
  --configs.cache_rules.[N].force_cache
    optional    string    body    Forcible cache, which specifies whether CDN PoPs ignore the **no-cache**, **private**, and **no-store** fields in the **Cache-Control** response header of the origin server. By default, this function is disabled. Forcible cache is used together with cache TTL source. For details about the restrictions and configuration effect, see section "PoP Cache Rules" in the *User Guide* of CDN. **on**: enabled. **off**: disabled.
  --configs.cache_rules.[N].match_type
    optional    string    body    Match type.
    - **all**: all files.
    - **file_extension**: file name extension.
    - **catalog**: directory.
    - **full_path**: full path.
    - **home_page**: homepage.
      > This parameter is optional when a single cache rule is configured. The default value is **all**.
      > This parameter is mandatory when multiple cache rules are configured.
  --configs.cache_rules.[N].match_value
    optional    string    body    Cache content based on the cache rule. If **match_type** is set to **all**, this parameter is left blank. If **match_type** is set to **file_extension**, the value of this parameter is a list of file types. A file type starts with a period (.). File types are separated by commas (,), for example, **.jpg,.zip,.exe**. Up to 20 file types are supported. If **match_type** is set to **catalog**, the value of this parameter is a list of directories. A directory starts with a slash (/). Directories are separated by commas (,), for example, **/test/folder01,/test/folder02**. Up to 20 directories are supported. If **match_type** is set to **full_path**, the value of this parameter is a full path. A full path starts with a slash (/). Wildcard characters (\*) are supported, for example, **/test/index.html,/test/\*.jpg**. When **match_type** is set to **home_page**, this parameter is left blank.
  --configs.cache_rules.[N].priority
    optional    integer    body    Priority of this rule. The default value is **1**. A larger value indicates a higher priority. The value ranges from 1 to 100. The priority of a rule must be unique.
  --configs.cache_rules.[N].ttl
    optional    integer    body    Cache TTL. The maximum cache age is 365 days.
     > The default value is **0**.
  --configs.cache_rules.[N].ttl_unit
    optional    string    body    Unit of the cache age. **s**: second; **m**: minute; **h**: hour; **d**: day.
  --configs.cache_rules.[N].url_parameter_type
    optional    string    body    URL parameters.
    - **del_params**: Ignore specific URL parameters.
    - **reserve_params**: Retain specific URL parameters.
    - **ignore_url_params**: Ignore all URL parameters.
    - **full_url**: Retain all URL parameters.
      > The default value is **full_url**.
  --configs.cache_rules.[N].url_parameter_value
    optional    string    body    URL parameter values, which are separated by commas (,). Up to 10 values can be set. 
     > This parameter is mandatory when **url_parameter_type** is set to **del_params** or **reserve_params**.
  --configs.compress.compress_max_length
    optional    integer    body    Maximum size of files to be compressed.
  --configs.compress.compress_min_length
    optional    integer    body    Minimum size of files to be compressed.
  --configs.compress.file_type
    optional    string    body    Formats of files to compress. Enter up to 200 characters.
    Use commas (,) to separate formats. Each format contains up to 50 characters.
    The default value is **.js,.html,.css,.xml,.json,.shtml,.htm** when smart compression is used for the first time. When this function is used again and this value is left empty, the result of the previous setting is used.
  --configs.compress.status
    optional    string    body    Whether smart compression is enabled. (**on**: enabled; **off**: disabled).
  --configs.compress.type
    optional    string    body    Smart compression type. (**gzip**: gzip; **br**: Brotli).
  --configs.flow_limit_strategy.[N].alarm_percent_threshold
    optional    integer    body    **Definition**
    Usage alarm threshold. When the domain name usage reaches this threshold, an alarm is sent.
    **Constraints**
    N/A
    **Range**
    10 to 90.
    **Default Value**
    N/A
  --configs.flow_limit_strategy.[N].ban_time
    optional    integer    body    **Definition**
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
  --configs.flow_limit_strategy.[N].item_type
    optional    string    body    **Definition**
    Usage cap type.
    **Constraints**
    N/A
    **Range**
    - bandwidth: bandwidth cap, in bit/s.
    - traffic: traffic cap, in byte.
    
    **Default Value**
    N/A
  --configs.flow_limit_strategy.[N].limit_value
    optional    integer    body    **Definition**
    Usage cap. When the usage of a domain name reaches this cap, CDN will be disabled for it.
    **Constraints**
    N/A
    **Range**
    The value must be a positive integer.
    **Default Value**
    N/A
  --configs.flow_limit_strategy.[N].strategy_type
    optional    string    body    **Definition**
    Measurement type.
    **Constraints**
    N/A
    **Range**
    - instant: instantaneous usage.
    - hour: hourly cumulative usage.
    - daily cumulative usage.
    
    **Default Value**
    N/A
  --configs.http_response_header.[N].action
    optional    string    body    Operation type of the HTTP response header. The value can be **set** or **delete**.
  --configs.http_response_header.[N].name
    optional    string    body    HTTP response header. Possible values: **Content-Disposition**, **Content-Language**, **Access-Control-Allow-Origin**, **Access-Control-Allow-Methods**, **Access-Control-Max-Age**, **Access-Control-Expose-Headers**, or custom headers. A header contains 1 to 100 characters, including letters, digits, and hyphens (-), and starts with a letter.
  --configs.http_response_header.[N].value
    optional    string    body    Value of the HTTP response header. A value contains 1 to 256 characters, including letters, digits, and special characters (.-_*#!%&+|^~'"/:;,=@?).
  --configs.ip_filter.type
    optional    string    body    IP ACL type. **off**: Disable the IP ACL. **black**: IP address blacklist. **white**: IP address whitelist.
  --configs.ip_filter.value
    optional    string    body    IP address blacklist or whitelist. This parameter is optional when **type** is set to **off**. A list contains up to 500 IP addresses and subnets, which are separated by commas (,). IPv6 addresses are supported. Duplicate IP addresses and IP address segments will be removed. Addresses with wildcard characters are not supported, for example, 192.168.0.*.
  --configs.origin_follow302_status
    optional    string    body    **Definition**
    Whether to enable redirect from origin. If the origin server uses 301/302 redirection, CDN PoPs redirect to the address specified in a 301/302 response, cache the resource, and return it to the user.
    **Constraints**
    N/A
    **Range**
    - on: enabled.
    - off: disabled.
    
    **Default Value**
    N/A
  --configs.origin_range_status
    optional    string    body    **Definition**
    Range requests for origin pull. A range request allows the origin server to send data of a specific range to a CDN PoP based on the range information in the HTTP request header.
    **Constraints**
    To enable range requests for origin pull, the origin server must support range requests, that is, requests with the Range field in the headers. Otherwise, origin pull may fail.
    **Range**
    - on: enabled.
    - off: disabled.
    
    **Default Value**
    N/A
  --configs.referer.include_empty
    optional    boolean    body    Whether a blank referer is included. A referer blacklist including blank referers indicates that requests without any referers are not allowed to access. A referer whitelist including blank referers indicates that requests without any referers are allowed to access. Default value: **false**.
  --configs.referer.type
    optional    string    body    Referer validation type. **off**: Disable referer validation. **black**: referer blacklist. **white**: referer whitelist.
  --configs.referer.value
    optional    string    body    Domain names or IP addresses, which are separated by commas (,). Wildcard domain names and domain names with port numbers are supported. Enter up to 500 domain names and IP addresses. The port number ranges from 1 to 65535.
  --configs.user_agent_filter.include_empty
    optional    boolean    body    Whether empty user agents are included. A User-Agent blacklist including empty user agents indicates that requests without a user agent are rejected. A User-Agent whitelist including empty user agents indicates that requests without a user agent are accepted. Possible values: **true** (included) and **false** (excluded). The default value is **false** for a blacklist and **true** for a whitelist.
  --configs.user_agent_filter.type
    optional    string    body    User-Agent blacklist or whitelist type.
    **off**: The User-Agent blacklist and whitelist is disabled.
    **black**: User-Agent blacklist.
    **white**: User-Agent whitelist.
  --configs.user_agent_filter.ua_list.[N]
    optional    array<string>    body    User-Agent blacklist or whitelist. This parameter is optional when **type** is set to **off**. Up to 10 rules can be configured. A rule contains up to 100 characters. When **ua_list** and **value** are both set, **ua_list** is used.
  --configs.user_agent_filter.value
    optional    string    body    User-Agent blacklist or whitelist. This parameter is optional when **type** is set to **off**. Up to 50 rules can be configured. A single rule contains up to 100 characters. Rules are separated by comma (,).
  --remark
    optional    string    body    **Definition**
    Domain name template description.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN UpdateDomainTemplate/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN UpdateDomainTemplate/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "configs": {
      "cache_rules": [
        {
          "follow_origin": "value",
          "force_cache": "value",
          "match_type": "value",
          "match_value": "value",
          "priority": 1,
          "ttl": 1,
          "ttl_unit": "value",
          "url_parameter_type": "value",
          "url_parameter_value": "value"
        }
      ],
      "compress": {
        "compress_max_length": 1,
        "compress_min_length": 1,
        "file_type": "value",
        "status": "value",
        "type": "value"
      },
      "flow_limit_strategy": [
        {
          "alarm_percent_threshold": 1,
          "ban_time": 1,
          "item_type": "value",
          "limit_value": 1,
          "strategy_type": "value"
        }
      ],
      "http_response_header": [
        {
          "action": "value",
          "name": "value",
          "value": "value"
        }
      ],
      "ip_filter": {
        "type": "value",
        "value": "value"
      },
      "origin_follow302_status": "value",
      "origin_range_status": "value",
      "referer": {
        "include_empty": true,
        "type": "value",
        "value": "value"
      },
      "user_agent_filter": {
        "include_empty": true,
        "type": "value",
        "ua_list": [
          {}
        ],
        "value": "value"
      }
    },
    "remark": "value",
    "tml_name": "value"
  },
  "path": {
    "tml_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN UpdateDomainTemplate/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error": {
    "error_code": "CDN.0001",
    "error_msg": "Parameter error."
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
