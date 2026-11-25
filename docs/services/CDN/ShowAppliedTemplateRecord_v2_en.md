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
    Time when the domain name template was applied. The value is a Unix timestamp, in milliseconds.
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
    string    **Definition**
    Match type.
    **Constraints**
    N/A
    **Range**
    - **all**: all files.
    - **file_extension**: file name extension
    - **catalog**: directory
    - **full_path**: full path
    - **home_page**: homepage
    
    **Default Value**
    N/A
  elements.[N].configs.cache_rules.[N].match_value
    string    **Definition**
    Cache rule match content.
    **Constraints**
    - When **match_type** is set to **all**, this parameter is left blank.
    - When **match_type** is set to **file_extension**, the value of this parameter is a list of up to 100 file types with up to 1,000 characters. A file type starts with a period (.). File types are separated by commas (,) or semicolons (;). Example: **.jpg,.zip,.exe**.
    - When **match_type** is set to **catalog**, the value of this parameter is a list of up to 20 directories with up to 255 characters. A directory starts with a slash (/). Directories are separated by commas (,) or semicolons (;). Example: **/test/folder01,/test/folder02**.
    - When **match_type** is set to **full_path**, the value of this parameter is a full path. A full path starts with a slash (/) and supports wildcard characters (\*). A cache rule can contain only one full path, for example, **/test/index.html** or **/test/\*.jpg**. /* is not allowed.
    - When **match_type** is set to **home_page**, this parameter is left blank.
    
    **Range**
    N/A
    **Default Value**
    N/A
  elements.[N].configs.cache_rules.[N].ttl
    integer    **Definition**
    TTL of a resource cached on CDN PoPs. The unit is specified by **ttl_unit**.
    **Constraints**
    The maximum cache TTL is 365 days.
    **Range**
    N/A
    **Default Value**
    0
  elements.[N].configs.cache_rules.[N].ttl_unit
    string    **Definition**
    Unit of the cache TTL.
    **Constraints**
    N/A
    **Range**
    - **s**: second.
    - **m**: minute.
    - **h**: hour.
    - **d**: day.
    
    **Default Value**
    N/A
  elements.[N].configs.cache_rules.[N].priority
    integer    **Definition**
    Cache rule priority. A larger value indicates a higher priority.
    **Constraints**
    The priority of a rule must be unique.
    **Range**
    1 to 1000
    **Default Value**
    N/A
  elements.[N].configs.cache_rules.[N].follow_origin
    string    **Definition**
    Source of the cache TTL, that is, whether CDN PoPs use the cache TTL set on the origin server or that set in cache rules on CDN.
    **Constraints**
    N/A
    **Range**
    - **on**: CDN PoPs use the TTL set on the origin server.
    - **off**: CDN PoPs use the TTL set in cache rules.
    - **min_ttl**: CDN PoPs use the shorter TTL between the TTL set on the origin server and that in cache rules.
    
    **Default Value**
    off
  elements.[N].configs.cache_rules.[N].force_cache
    string    **Definition**
    Forcible cache. Specify whether CDN PoP cache ignores the **no-cache**, **private**, and **no-store** fields in the **Cache-Control** response header sent from the origin server.
    **Constraints**
    Forcible cache is used together with cache TTL source. For details about the restrictions and configuration effect, see section "PoP Cache Rules" in the *User Guide* of CDN.
    **Range**
    - **on**: enabled
    - **off**: disabled
    
    **Default Value**
    off
  elements.[N].configs.cache_rules.[N].url_parameter_type
    string    **Definition**
    URL parameter filtering.
    **Constraints**
    N/A
    **Range**
    - **del_params**: Ignore specific URL parameters.
    - **reserve_params**: Retain specific URL parameters.
    - **ignore_url_params**: Ignore all URL parameters.
    - **full_url**: Retain all URL parameters.
    
    **Default Value**
    full_url
  elements.[N].configs.cache_rules.[N].url_parameter_value
    string    **Definition**
    URL parameters.
    **Constraints**
    - Enter up to 30 parameters.
    - Separate parameters by commas (,) or semicolons (;).
    - This parameter is mandatory when **url_parameter_type** is set to **del_params** or **reserve_params**.
    
    **Range**
    N/A
    **Default Value**
    N/A
  elements.[N].configs.cache_rules.[N].stale_while_revalidate
    string    **Definition**
    If the Cache-Control on your origin server includes stale-while-revalidate=*** (specific duration), you can enable this SWR feature on CDN. This allows clients to use stale resources cached on CDN PoPs, as long as the specified SWR duration has not elapsed. At the same time, CDN pulls and caches the latest resources from the origin server to serve future user requests.
    **Constraints**
    N/A
    **Range**
    - **on**: enabled
    - **off**: disabled
    
    **Default Value**
    **off**: disabled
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
  elements.[N].configs.origin_request_header.[N].name
    string    Name of a retrieval request header. It contains 1 to 64 characters, including letters, digits, and hyphens (-).
  elements.[N].configs.origin_request_header.[N].value
    string    Value of the retrieval request header. This parameter is optional for the delete operation. The value contains 1 to 512 characters. Variables, for example, *$client_ip* and *$remote_port*, are not supported.
  elements.[N].configs.origin_request_header.[N].action
    string    Operation type of the retrieval request header. Possible values: **delete** and **set**. A request header field can only be deleted or set. **set**: If the header does not exist in the original retrieval request, add the header before setting its value.
  elements.[N].configs.https.https_status
    string    **Definition**
    Certificate status.
    **Constraints**
    N/A
    **Range**
    - **on**: enabled
    - **off**: disabled
    
    **Default Value**
    N/A
  elements.[N].configs.https.certificate_type
    string    **Definition**
    Certificate category.
    **Constraints**
    N/A
    **Range**
    - **server**: international certificate
    - **server_sm**: Chinese (SM) certificate
    
    **Default Value**
    N/A
  elements.[N].configs.https.certificate_source
    integer    **Definition**
    Certificate source.
    **Constraints**
    This parameter is mandatory when a certificate is configured.
    **Range**
    - **0**: your certificate.
    - **2**: SCM certificate.
    
    **Default Value**
    N/A
  elements.[N].configs.https.scm_certificate_id
    string    **Definition**
    SCM certificate ID, which can be obtained using the CCM API for listing certificates.
    **Constraints**
    This parameter is mandatory when an SCM certificate is configured.
    **Range**
    N/A
    **Default Value**
    N/A
  elements.[N].configs.https.certificate_name
    string    **Definition**
    Certificate name.
    **Constraints**
    - This parameter is mandatory when a certificate is configured.
    - The value can contain 3 to 64 characters.
    
    **Range**
    N/A
    **Default Value**
    N/A
  elements.[N].configs.https.certificate_value
    string    **Definition**
    Certificate used by the HTTPS protocol.
    **Constraints**
    - Only the PEM format is supported.
    - This parameter is mandatory when a certificate is configured.
    - A complete certificate chain is required.
    
    **Range**
    The certificate chain cannot exceed 20 KB.
    **Default Value**
    N/A
  elements.[N].configs.https.private_key
    string    **Definition**
    Private key used by the HTTPS protocol.
    **Constraints**
    - This parameter is mandatory when a certificate is configured.
    - Only the PEM format is supported.
    
    **Range**
    N/A
    **Default Value**
    N/A
  elements.[N].configs.https.enc_certificate_value
    string    **Definition**
    Encryption certificate content.
    **Constraints**
    - This parameter is mandatory when a Chinese (SM) certificate is used.
    - Only the PEM format is supported.
    
    **Range**
    N/A
    **Default Value**
    N/A
  elements.[N].configs.https.enc_private_key
    string    **Definition**
    Encryption private key.
    **Constraints**
    - This parameter is mandatory when a Chinese (SM) certificate is used.
    - Only the PEM format is supported.
    
    **Range**
    N/A
    **Default Value**
    N/A
  elements.[N].configs.https.certificates.[N].certificate_source
    integer    Certificate source. **0**: your own certificate. **2**: SCM certificate.
  elements.[N].configs.https.certificates.[N].scm_certificate_id
    string    SCM certificate ID.
  elements.[N].configs.https.certificates.[N].certificate_type
    string    Certificate type. **server**: international certificate; **server_sm**: Chinese (SM2) certificate.
  elements.[N].configs.https.certificates.[N].certificate_name
    string    Certificate name, which contains 3 to 64 characters.
  elements.[N].configs.https.certificates.[N].certificate_value
    string    Certificate used by the HTTPS protocol.
     > The value must be PEM encoded.
  elements.[N].configs.https.certificates.[N].private_key
    string    Private key used by the HTTPS protocol.
     > The value must be PEM encoded.
  elements.[N].configs.https.certificates.[N].enc_certificate_value
    string    Encryption certificate. This parameter is mandatory for a Chinese (SM2) certificate.
     > The value must be PEM encoded.
  elements.[N].configs.https.certificates.[N].enc_private_key
    string    Encryption private key. This parameter is mandatory for a Chinese (SM2) certificate.
     > The value must be PEM encoded.
  elements.[N].configs.https.http2_status
    string    **Definition**
    Whether to enable HTTP/2 to allow clients to use HTTP/2 when accessing CDN PoPs.
    **Constraints**
    When **https_status** is set to **off**, this parameter does not take effect.
    **Range**
    - **on**: yes
    - **off**: no
    
    **Default Value**
    off
  elements.[N].configs.https.ocsp_stapling_status
    string    **Definition**
    Whether to enable OCSP stapling.
    **Constraints**
    N/A
    **Range**
    - **on**: yes
    - **off**: no
    
    **Default Value**
    N/A
  elements.[N].configs.quic.status
    string    Status. The options are **on** (enabled) and **off** (disabled).
  elements.[N].configs.force_redirect.status
    string    Whether force redirect is enabled. (**on**: enabled; **off** disabled).
  elements.[N].configs.force_redirect.type
    string    Force redirect type. (**http**: force redirect to HTTP; **https**: force redirect to HTTPS).
  elements.[N].configs.force_redirect.redirect_code
    integer    Redirect status code 301 or 302.
  elements.[N].configs.https_tls_version.tls_version
    string    **Definition**
    Transport Layer Security (TLS) protocol, that is, TLS version settings.
    **Constraints**
    - Enable at least one version.
    - Enable only one version or consecutive versions. For example, you cannot enable TLS 1.0 and TLS 1.2 but disable TLS 1.1.
    - Separate versions by commas (,). Example: **TLSv1.1,TLSv1.2**.
    - An international HTTPS certificate has been enabled before you configure TLS versions.
    
    **Range**
    Range: **TLSv1.0**, **TLSv1.1**, **TLSv1.2**, and **TLSv1.3**.
    
    **Default Value**
    N/A
  elements.[N].configs.https_tls_version.cipher_suite_group
    string    **Definition**
    Cipher suite groups.
    **Constraints**
    Strong cipher suites are not supported if only TLS 1.0, TLS 1.1, or both are selected.
    **Range**
    - **default**: default cipher suites
    - **general**: moderate cipher suites
    - **strict**: strong cipher suites
    - **custom**: custom cipher suites
    
    **Default Value**
    N/A
  elements.[N].configs.https_tls_version.cipher_suite
    string    **Definition**
    Cipher suites.
    **Constraints**
    - This parameter is mandatory when custom cipher suites are selected.
    - Separate multiple cipher suites with commas (,).
    
    **Range**
    - ECDHE-ECDSA-AES128-GCM-SHA256
    - ECDHE-ECDSA-AES256-GCM-SHA384
    - ECDHE-RSA-AES128-GCM-SHA256
    - ECDHE-RSA-AES256-GCM-SHA384
    - DHE-RSA-AES128-GCM-SHA256
    - DHE-RSA-AES256-GCM-SHA384
    - ECDHE-ECDSA-AES128-SHA256
    - ECDHE-ECDSA-AES256-SHA384
    - ECDHE-RSA-AES128-SHA
    - ECDHE-RSA-AES128-SHA256
    - ECDHE-RSA-AES256-SHA
    - ECDHE-RSA-AES256-SHA384
    - DHE-RSA-AES128-SHA
    - DHE-RSA-AES128-SHA256
    - DHE-RSA-AES256-SHA
    - DHE-RSA-AES256-SHA256
    - AES128-GCM-SHA256
    - AES256-GCM-SHA384
    - AES128-SHA256
    - AES256-SHA256
    - ECDHE-ECDSA-CHACHA20-POLY1305
    - ECDHE-RSA-CHACHA20-POLY1305
    - DHE-RSA-CHACHA20-POLY1305
    - ECDHE-ECDSA-AES128-SHA
    - ECDHE-ECDSA-AES256-SHA
    - AES128-SHA
    - AES256-SHA
    - DES-CBC3-SHA
    - RC4-SHA
    
    **Default Value**
    N/A
  elements.[N].configs.access_area_filter.[N].type
    string    Rule type.
      - **black**: blacklist. Users in regions specified in the blacklist cannot access resources and status code 403 is returned.
      - **white**: whitelist. Only users in regions specified in the whitelist can access resources. Status code 403 is returned for other users.
  elements.[N].configs.access_area_filter.[N].content_type
    string    Content type.
      - **all**: The rule takes effect for all files.
      - **file_directory**: The rule takes effect for resources in the specified directory.
      - **file_path**: The rule takes effect for resources corresponding to the path.
  elements.[N].configs.access_area_filter.[N].content_value
    string    Rule. When **content_type** is set to **all**, this parameter is empty or not passed.
    When **content_type** is set to **file_directory**, the value must start with a slash (/) and multiple directories are separated by commas (,), for example, **/test/folder01,/test/folder02**. Up to 100 directories can be entered.
    When **content_type** is set to **file_path**, the value must start with a slash (/) or wildcard (\*). Up to two wildcards (\*) are allowed and they cannot be consecutive. Multiple paths are separated by commas (,), for example, **/test/a.txt,/test/b.txt**. Up to 100 paths can be entered.
      > - Each whitelist or blacklist rule must be unique.
      > - You can configure only one rule for all files.
  elements.[N].configs.access_area_filter.[N].area
    string    Regions to which the rule applies. Multiple regions are separated by commas (,), for example, **CN_IN,AF,IE,EG,AU** (Chinese mainland, Afghanistan, Ireland, Egypt, and Australia). For details about the location codes, see the *Appendix - Geographical Location Codes.*
  elements.[N].configs.access_area_filter.[N].exception_ip
    string    Exception IP addresses excluded from this rule.
  elements.[N].configs.url_auth.status
    string    Whether URL validation is enabled. The options are **on** (enabled) and **off** (disabled).
  elements.[N].configs.url_auth.type
    string    Authentication method.
    **type_a**: method A.
    **type_b**: method B.
    **type_c1**: method C1.
    **type_c2**: method C2.
  elements.[N].configs.url_auth.expire_time
    integer    Expiration time. The value ranges from 0 to 31536000, in seconds.
  elements.[N].configs.url_auth.sign_method
    string    Encryption algorithm.
    The value can be **md5** or **sha256**.
  elements.[N].configs.url_auth.match_type
    string    Authentication scope.
    **all**: all files.
    **include_file_extension**: files with specified extensions.
    **exclude_file_extension**: files without specified extensions.
  elements.[N].configs.url_auth.match_rule
    string    Rules for matching files to authenticate. This parameter is left blank when **match_type** is set to **all**. When **match_type** is set to **include_file_extension** or **exclude_file_extension**, enter the file name extensions. Start an extension with a period (.) and separate multiple extensions by commas (,). Example: **.jpg,.zip,.exe**
  elements.[N].configs.url_auth.inherit_config.status
    string    Whether to enable authentication inheritance. The options are **on** (enabled) and **off** (disabled).
  elements.[N].configs.url_auth.inherit_config.inherit_type
    string    **Definition**
    Adds the authentication parameter to TS and MP4 files under M3U8/MPD index files, so that the files can be played after authentication succeeds.
    **Constraints**
    - Separate parameters by commas (,). Example: **m3u8,mpd**.
    - This parameter is mandatory when authentication inheritance is enabled.
    
    **Range**
    - **m3u8**
    - **mpd**
    
    **Default Value**
    N/A
  elements.[N].configs.url_auth.inherit_config.inherit_time_type
    string    Time type of the files that inherits authentication settings.
    **sys_time**: current system time. **parent_url_time**: time when a user accesses the M3U8/MPD file.
     > This parameter is mandatory when authentication inheritance is enabled.
  elements.[N].configs.url_auth.key
    string    Signing key.
    The value contains 6 to 32 characters, including letters and digits.
  elements.[N].configs.url_auth.backup_key
    string    Secondary key.
    The value contains 6 to 32 characters, including letters and digits.
  elements.[N].configs.url_auth.sign_arg
    string    Authentication parameter. The value contains 1 to 100 characters, including letters, digits, and underscores (_). The value cannot start with a digit.
  elements.[N].configs.url_auth.time_format
    string    Time format.
    **dec**: decimal.
    **hex**: hexadecimal.
    Method A supports only the decimal format.
    Method B supports only the decimal format.
    Method C1 supports only the hexadecimal format.
    Method C2 supports both decimal and hexadecimal formats.
  elements.[N].configs.url_auth.time_arg
    string    Time parameter name, which is optional when **type** is set to **type_c2**. The name contains 1 to 100 characters. It must start with a letter and can contain letters, digits, and underscores (_). The default time parameter of the signing method C2 is **timestamp**.
  elements.[N].configs.rules.[N].rule_id
    string    **Definition**
    Rule ID.
    **Constraints**
    N/A
    **Range**
    N/A
  elements.[N].configs.rules.[N].name
    string    **Definition**
    Rule name.
    **Constraints**
    N/A
    **Range**
    N/A
  elements.[N].configs.rules.[N].status
    string    Rule status. The value can be on (enabled) or off (disabled).
  elements.[N].configs.rules.[N].priority
    integer    **Definition**
    Rule priority. A larger value indicates a higher priority.
    **Constraints**
    N/A
    **Range**
    1 to 1000
  elements.[N].configs.rules.[N].conditions.match.logic
    string    **Definition**
    Logical operator.
    **Constraints**
    N/A
    **Range**
    - and: AND relationship.
    - or: OR relationship.
    
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].conditions.match.criteria.[N].match_target_type
    string    **Definition**
    Match target type.
    **Constraints**
    N/A
    **Range**
    - scheme: protocol used by a client request.
    - method: request method used by a client request.
    - path: URL requested by a client.
    - arg: query parameters in a request URL.
    - extension: file name extension of content requested by a client.
    - filename: file name of content requested by a client.
    - header: HTTP request headers.
    - clientip: IP address of a client.
    - clientip_version: IP version of a client request.
    - ua: User-Agent of a client request.
    - ngx_variable: Nginx variables.
    
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].conditions.match.criteria.[N].match_target_name
    string    **Definition**
    Match target name.
    **Constraints**
    N/A
    **Range**
    - When the match target type is set to scheme, method, path, extension, filename, or ua, the parameter is left blank.
    - When the match target type is set to arg, the value is the name of a query parameter. It can contain 1 to 100 characters, including letters, digits, hyphens (-), and underscores (_). It must start with a letter.
    - When the match target type is set to header, the value is the name of a request header. It can contain 1 to 100 characters, including letters, digits, hyphens (-), and underscores (_). It must start with a letter.
    - When the match target type is set to clientip, the value is an IP address source. It can be connect (connecting IP) or xff (x-forwarded-for header).
    - When the match target type is set to clientip_version, the value is an IP version source. It can be connect (connecting IP) or xff (x-forwarded-for header).
    - When the match target type is set to ngx_variable, the value is an Nginx variable name. It can be $protocol, $arg_, $http_, $scheme, $uri, $ssl_protocol, $ssl_server_name, $remote_addr, $http2, $request_method, or $sent_http_.
    
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].conditions.match.criteria.[N].match_type
    string    **Definition**
    Match algorithm.
    **Constraints**
    N/A
    **Range**
    contains：Any condition specified in match_pattern is matched.
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].conditions.match.criteria.[N].match_pattern.[N]
    array<string>    **Definition**
    Match content.
    **Constraints**
    N/A
    **Range**
    - When the match target type is set to scheme, the value can be HTTP or HTTPS.
    - When the match target type is set to method, the value can be GET, PUT, POST, DELETE, HEAD, OPTIONS, PATCH, TRACE or CONNECT.
    - When the match target type is set to clientip_version, the value can be IPv4 or IPv6.
    - When the match target type is set to path or ua, the value supports wildcard characters (*).
    
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].conditions.match.criteria.[N].negate
    boolean    **Definition**
    Whether to perform negation. This parameter is used together with match_type. For example, if negate is set to true and match_type is set to contains, the actual service logic is converted to not_contains.
    **Constraints**
    N/A
    **Range**
    - true: negated.
    - false: not negated.
    
    **Default Value**
    false
  elements.[N].configs.rules.[N].conditions.match.criteria.[N].case_sensitive
    boolean    **Definition**
    Case insensitive or not.
    **Constraints**
    N/A
    **Range**
    - true: case sensitive.
    - false: case-insensitive.
    
    **Default Value**
    false
  elements.[N].configs.rules.[N].conditions.match.criteria.[N].logic
    string    **Definition**
    Nested condition logic operator.
    **Constraints**
    N/A
    **Range**
    - and: AND relationship.
    - or: OR relationship.
    
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].actions.[N].flexible_origin.[N].sources_type
    string    **Definition**
    Origin server type.
    **Constraints**
    N/A
    **Range**
    - ipaddr: origin server IP address.
    - domain: origin server domain name.
    - obs_bucket: OBS bucket domain name.
    - third_bucket: third-party bucket domain name.
    
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].actions.[N].flexible_origin.[N].ip_or_domain
    string    **Definition**
    IP address or domain name of the origin server.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].actions.[N].flexible_origin.[N].obs_bucket_type
    string    **Definition**
    OBS bucket type.
    **Constraints**
    Mandatory when the origin server is an OBS bucket.
    **Range**
    - private: private bucket.
    - public: public bucket.
    
    **Default Value**
    public
  elements.[N].configs.rules.[N].actions.[N].flexible_origin.[N].bucket_access_key
    string    **Definition**
    Access key of the third-party bucket.
    **Constraints**
    Mandatory when the origin server is a third-party bucket.
    **Range**
    N/A
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].actions.[N].flexible_origin.[N].bucket_secret_key
    string    **Definition**
    Secret key of the third-party bucket.
    **Constraints**
    Mandatory when the origin server is a third-party bucket.
    **Range**
    N/A
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].actions.[N].flexible_origin.[N].bucket_region
    string    **Definition**
    Region of the third-party bucket.
    **Constraints**
    Mandatory when the origin server is a third-party bucket.
    **Range**
    N/A
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].actions.[N].flexible_origin.[N].bucket_name
    string    **Definition**
    Name of the third-party bucket.
    **Constraints**
    Mandatory when the origin server is a third-party bucket.
    **Range**
    N/A
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].actions.[N].flexible_origin.[N].host_name
    string    **Definition**
    Host header.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    Acceleration domain name.
  elements.[N].configs.rules.[N].actions.[N].flexible_origin.[N].origin_protocol
    string    **Definition**
    Request protocol for CDN origin pull.
    **Constraints**
    N/A
    **Range**
    - follow: same as user.
    - http: HTTP.
    - https: HTTPS.
    
    **Default Value**
    http
  elements.[N].configs.rules.[N].actions.[N].flexible_origin.[N].http_port
    integer    **Definition**
    HTTP port.
    **Constraints**
    N/A
    **Range**
    1 to 65,535.
    **Default Value**
    80
  elements.[N].configs.rules.[N].actions.[N].flexible_origin.[N].https_port
    integer    **Definition**
    HTTPS port.
    **Constraints**
    N/A
    **Range**
    1 to 65,535.
    **Default Value**
    443
  elements.[N].configs.rules.[N].actions.[N].flexible_origin.[N].priority
    integer    **Definition**
    Priority. A larger value indicates a higher priority.
    **Constraints**
    N/A
    **Range**
    1 to 100.
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].actions.[N].flexible_origin.[N].weight
    integer    **Definition**
    Weight. A larger value indicates that content is pulled from this origin server more frequently. If there are multiple origin servers with the same priority, the weight determines the proportion of content pulled from each origin server.
    **Constraints**
    N/A
    **Range**
    1 to 100.
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].actions.[N].origin_request_header.[N].name
    string    Name of a retrieval request header. It contains 1 to 64 characters, including letters, digits, and hyphens (-).
  elements.[N].configs.rules.[N].actions.[N].origin_request_header.[N].value
    string    Value of the retrieval request header. This parameter is optional for the delete operation. The value contains 1 to 512 characters. Variables, for example, *$client_ip* and *$remote_port*, are not supported.
  elements.[N].configs.rules.[N].actions.[N].origin_request_header.[N].action
    string    Operation type of the retrieval request header. Possible values: **delete** and **set**. A request header field can only be deleted or set. **set**: If the header does not exist in the original retrieval request, add the header before setting its value.
  elements.[N].configs.rules.[N].actions.[N].http_response_header.[N].name
    string    HTTP response header. Possible values: **Content-Disposition**, **Content-Language**, **Access-Control-Allow-Origin**, **Access-Control-Allow-Methods**, **Access-Control-Max-Age**, **Access-Control-Expose-Headers**, or custom headers. A header contains 1 to 100 characters, including letters, digits, and hyphens (-), and starts with a letter.
  elements.[N].configs.rules.[N].actions.[N].http_response_header.[N].value
    string    Value of the HTTP response header. A value contains 1 to 256 characters, including letters, digits, and special characters (.-_*#!%&+|^~'"/:;,=@?).
  elements.[N].configs.rules.[N].actions.[N].http_response_header.[N].action
    string    Operation type of the HTTP response header. The value can be **set** or **delete**.
  elements.[N].configs.rules.[N].actions.[N].access_control.type
    string    **Definition**
    Access control type.
    **Constraints**
    N/A
    **Range**
    - block: Block.
    - trust: Allow.
    
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].actions.[N].request_limit_rule.limit_rate_after
    integer    **Definition**
    Rate limit condition.
    > For example, type=size,limit_rate_after=50 indicates that the speed is limited to the value of limit_rate_value after 50 bytes are transmitted.
    
    **Constraints**
    N/A
    **Range**
    0 to 1,073,741,824, in bytes.
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].actions.[N].request_limit_rule.limit_rate_value
    integer    **Definition**
    Rate limit, that is, the maximum access speed after the rate limit is reached.
    **Constraints**
    N/A
    **Range**
    0 to 104,857,600, in bit/s.
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].actions.[N].origin_request_url_rewrite.rewrite_type
    string    **Definition**
    Rewrite method.
    **Constraints**
    N/A
    **Range**
    - simple: exact.
    - wildcard: capturing.
    - regex: regular expression. (for whitelisted customers only. Submit a service ticket to enable this function.)
    
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].actions.[N].origin_request_url_rewrite.source_url
    string    **Definition**
    URI to rewrite.
    **Constraints**
    This parameter is mandatory when rewrite_type is set to wildcard or regex.
    When rewrite_type is set to regex, this parameter must start with ^/. Example: ^/test.
    **Range**
    - Enter 1 to 512 characters.
    - Wildcards (*) are supported. Example: /test/*/*.mp4.
    - A URI starts with a slash (/) and does not contain http://, https://, or the domain name.
    
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].actions.[N].origin_request_url_rewrite.target_url
    string    **Definition**
    URI after rewrite.
    **Constraints**
    **Range**
    - Enter 1 to 256 characters.
    - A URI starts with a slash (/) and does not contain http://, https://, or the domain name.
    
    > The nth wildcard (*) field can be captured by $n, where n = 1, 2, 3, .... Example: /newtest/$1/$2.jpg.
    
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].actions.[N].cache_rule.ttl
    integer    **Definition**
    TTL of a resource cached on CDN PoPs.
    **Constraints**
    Up to 365 days.
    **Range**
    N/A
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].actions.[N].cache_rule.ttl_unit
    string    **Definition**
    Unit of the cache TTL.
    **Constraints**
    N/A
    **Range**
    - s: second.
    - m: minute.
    - h: hour.
    - d: day.
    
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].actions.[N].cache_rule.follow_origin
    string    **Definition**
    Source of the cache TTL, that is, whether CDN PoPs use the cache TTL set on the origin server or that set in cache rules on CDN.
    **Constraints**
    N/A
    **Range**
    - on: CDN PoPs use the TTL set on the origin server.
    - off: CDN PoPs use the TTL set in cache rules.
    - min_ttl: CDN PoPs use the shorter TTL between the TTL set on the origin server and that in cache rules.
    
    **Default Value**
    off
  elements.[N].configs.rules.[N].actions.[N].cache_rule.force_cache
    string    **Definition**
    Forcible cache. Specify whether CDN PoP cache ignores the no-cache, private, and no-store fields in the Cache-Control response header sent from the origin server.
    **Constraints**
    Forcible cache is used together with cache TTL source. For details about the restrictions and configuration effect, see section "PoP Cache Rules" in the User Guide of CDN.
    **Range**
    - on: enabled.
    - off: disabled.
    
    **Default Value**
    off
  elements.[N].configs.rules.[N].actions.[N].request_url_rewrite.rewrite_type
    string    **Definition**
    Rewrite method.
    **Constraints**
    - The **regex** option is a controlled feature and is available only to whitelisted users.
    
    **Range**
    - **simple**: exact
    - **regex**: regular expression
    
    **Default Value**
    **simple**: exact
  elements.[N].configs.rules.[N].actions.[N].request_url_rewrite.source_url
    string    **Definition**
    URI to rewrite.
    **Constraints**
    - This parameter is mandatory when **rewrite_type** is set to **wildcard** or **regex**.
    - If **rewrite_type** is set to **regex**, the value must start with ^/, for example, ^/test.
    
    **Range**
    - The value can contain 1 to 512 characters.
    - Wildcards (\*) are supported, for example, **/test/\*/\*.mp4**.
    - A URI must start with a slash (/) and cannot contain **http://**, **https://**, or the domain name.
    
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].actions.[N].request_url_rewrite.redirect_status_code
    integer    **Definition**
    Redirection status code.
    **Constraints**
    N/A
    **Range**
    - **301**: The resource is moved permanently.
    - **302**: This page is temporarily unavailable for unforeseen reasons.
    - **303**: This status code is used to redirect after a PUT or POST request, so that refreshing the result page does not re-trigger the operation.
    - **307**: This page is temporarily unavailable for unforeseen reasons.
    
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].actions.[N].request_url_rewrite.redirect_url
    string    **Definition**
    Redirection URL.
    **Constraints**
    - A target URL starts with a slash (/) and does not contain **http://**, **https://**, or the domain name. Example: **/test/index.html**.
    - When the match type is set to full path, the wildcard (\*) can be captured by **$1**. For example, if the content is **/test/\*.jpg** and the redirection URL is **/newtest/$1.jpg**, when a user requests **/test/11.jpg**, **$1** is replaced by **11**, so the requested URL after redirection is **/newtest/11.jpg**.
    
    **Range**
    N/A
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].actions.[N].request_url_rewrite.redirect_host
    string    **Definition**
    Domain name to which client requests are redirected.
    **Constraints**
    N/A
    **Range**
    - Enter 1 to 255 characters.
    - Start with http:// or https://.
    
    **Default Value**
    Acceleration domain name.
  elements.[N].configs.rules.[N].actions.[N].request_url_rewrite.execution_mode
    string    **Definition**
    Action.
    **Constraints**
    N/A
    **Range**
    - redirect: If the requested URL matches this rule, the request is redirected to the target URL. After this rule is executed, if other rules exist, CDN continues to execute these rules.
    - break: If the requested URL matches this rule, the request is redirected to the target URL. After this rule is executed, CDN does not execute any other rules and returns status code 200. You cannot set the redirection host or status code.
    
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].actions.[N].request_url_rewrite.inherit_param
    string    **Definition**
    Whether the redirection URL carries request parameters.
    **Constraints**
    N/A
    **Range**
    - **on**: carried
    - **off**: not carried
    
    **Default Value**
    **on**: carried
  elements.[N].configs.rules.[N].actions.[N].browser_cache_rule.cache_type
    string    **Definition**
    Cache effective type.
    **Constraints**
    N/A
    **Range**
    - follow_origin: The cache policy of the origin server, that is, the setting of the Cache-Control header, is used.
    - ttl: The TTL set in this rule is used.
    - never: Browsers do not cache the resources.
    
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].actions.[N].browser_cache_rule.ttl
    integer    **Definition**
    Cache TTL.
    **Constraints**
    - The maximum cache TTL is 365 days.
    - This parameter is mandatory when the cache effective type is set to **ttl**.
    
    **Range**
    N/A
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].actions.[N].browser_cache_rule.ttl_unit
    string    **Definition**
    Unit of the cache TTL.
    **Constraints**
    Mandatory when the cache effective type is set to ttl.
    **Range**
    - s：second.
    - m：minute.
    - h：hour.
    - d：day.
    
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].actions.[N].error_code_cache.[N].code
    integer    **Definition**
    Error codes to cache.
    **Constraints**
    N/A
    **Range**
    - 3xx: 301, 302
    - 4xx: 400, 403, 404, 405, 414
    - 5xx: 501, 502, 503, 504
    
    **Default Value**
    N/A
  elements.[N].configs.rules.[N].actions.[N].error_code_cache.[N].ttl
    integer    **Definition**
    Error code cache TTL.
    **Constraints**
    N/A
    **Range**
    0 to 31,536,000, in seconds.
    > The cache TTL of 3XX status codes ranges from 0s to 20s.
    
    **Default Value**
    N/A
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
