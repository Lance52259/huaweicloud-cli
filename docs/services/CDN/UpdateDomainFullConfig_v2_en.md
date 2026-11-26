# UpdateDomainFullConfig

This API is used to modify the domain name configuration. You can modify the service type, service area, remarks, IPv6, origin protocol, origin URL rewriting, advanced origin, range request, redirect from origin, ETag verification, origin response timeout, origin request header, HTTPS, TLS version, force redirect, HSTS, HTTP/2, OCSP stapling, QUIC, cache rule, status code cache TTL, referer validation, IP ACL, User-Agent ACL, token authentication, remote authentication, IP access frequency, HTTP header, custom error page, smart compression, request rate limiting, WebSocket, video seek, origin SNI, access URL rewriting, browser cache TTL, geo-blocking settings, client certificate, and TLS version and cipher suite settings.

- Service: CDN (CDN)
- API Version: v2
- Request: `PUT /v1.1/cdn/configuration/domains/{{domain_name}}/configs`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_name
    required    string    path    Domain name.
  --enterprise_project_id
    optional    string    query    ID of the enterprise project that the domain name to be modified belongs to. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects.
     > This parameter is mandatory when you use an IAM user to call this API.
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
  --configs.access_area_filter.[N].area
    optional    string    body    Regions to which the rule applies. Multiple regions are separated by commas (,), for example, **CN_IN,AF,IE,EG,AU** (Chinese mainland, Afghanistan, Ireland, Egypt, and Australia). For details about the location codes, see the *Appendix - Geographical Location Codes.*
  --configs.access_area_filter.[N].content_type
    optional    string    body    Content type.
      - **all**: The rule takes effect for all files.
      - **file_directory**: The rule takes effect for resources in the specified directory.
      - **file_path**: The rule takes effect for resources corresponding to the path.
  --configs.access_area_filter.[N].content_value
    optional    string    body    Rule. When **content_type** is set to **all**, this parameter is empty or not passed.
    When **content_type** is set to **file_directory**, the value must start with a slash (/) and multiple directories are separated by commas (,), for example, **/test/folder01,/test/folder02**. Up to 100 directories can be entered.
    When **content_type** is set to **file_path**, the value must start with a slash (/) or wildcard (\*). Up to two wildcards (\*) are allowed and they cannot be consecutive. Multiple paths are separated by commas (,), for example, **/test/a.txt,/test/b.txt**. Up to 100 paths can be entered.
      > - Each whitelist or blacklist rule must be unique.
      > - You can configure only one rule for all files.
  --configs.access_area_filter.[N].exception_ip
    optional    string    body    Exception IP addresses excluded from this rule.
  --configs.access_area_filter.[N].type
    optional    string    body    Rule type.
      - **black**: blacklist. Users in regions specified in the blacklist cannot access resources and status code 403 is returned.
      - **white**: whitelist. Only users in regions specified in the whitelist can access resources. Status code 403 is returned for other users.
  --configs.bandwidth_alarm_strategy.status
    optional    string    body    **Definition**
    Whether the bandwidth alarm feature is enabled.
    **Constraints**
    N/A
    **Range**
    - **on**: enabled
    - **off**: disabled
    
    **Default Value**
    **off**: disabled
  --configs.bandwidth_alarm_strategy.value
    optional    integer    body    **Definition**
    Bandwidth alarm threshold, in bit/s.
    **Constraints**
    - This parameter is mandatory when **status** is set to **on**.
    
    **Range**
    1000000 to 10000000000000
    **Default Value**
    N/A
  --configs.browser_cache_rules.[N].cache_type
    optional    string    body    Cache effective type.
      - **follow_origin**: The cache policy of the origin server, that is, the setting of the **Cache-Control header**, is used.
      - **ttl**: The TTL set in this rule is used.
      - **never**: Browsers do not cache the resources.
  --configs.browser_cache_rules.[N].condition.match_type
    optional    string    body    **Definition**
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
  --configs.browser_cache_rules.[N].condition.match_value
    optional    string    body    **Definition**
    Cache content based on the cache rule.
    **Constraints**
    - When **match_type** is set to **all**, this parameter is left blank.
    - When **match_type** is set to **file_extension**, the value of this parameter is a list of up to 20 file types. A file type starts with a period (.). File types are separated by commas (,). Example: **.jpg,.zip,.exe**.
    - When **match_type** is set to **catalog**, the value of this parameter is a list of up to 20 directories. A directory starts with a slash (/). Directories are separated by commas (,). Example: **/test/folder01,/test/folder02**.
    - When **match_type** is set to **full_path**, the value of this parameter is a full path. A full path starts with a slash (/) and supports wildcard characters (\*), but cannot end with a wildcard (\*). A wildcard (\*) can only follow the last slash (/). A rule can contain only one full path. Example: **/test/index.html** or **/test/\*.jpg**.
    - When **match_type** is set to **home_page**, this parameter is left blank.
    
    **Range**
    N/A
    **Default Value**
    N/A
  --configs.browser_cache_rules.[N].condition.priority
    optional    integer    body    **Definition**
    Priority of the browser cache rule. A larger value indicates a higher priority.
    **Constraints**
    The priority of a rule must be unique.
    **Range**
    - 1 to 1000
    
    **Default Value**
    N/A
  --configs.browser_cache_rules.[N].ttl
    optional    integer    body    Cache TTL. The maximum TTL is 365 days.
      > This parameter is mandatory when the cache effective type is set to **ttl**.
  --configs.browser_cache_rules.[N].ttl_unit
    optional    string    body    Unit of the cache TTL. Possible values: **s** (second), **m** (minute), **h** (hour), and **d** (day).
      > This parameter is mandatory when the cache effective type is set to **ttl**.
  --configs.business_type
    optional    string    body    **Definition**
    Service type.
    **Constraints**
    Whole site acceleration cannot be changed to other service types.
    **Range**
    - **web**: website acceleration
    - **download**: file download acceleration
    - **video**: on-demand service acceleration
    
    **Default Value**
    N/A
  --configs.cache_rules.[N].follow_origin
    optional    string    body    **Definition**
    Source of the cache TTL, that is, whether CDN PoPs use the cache TTL set on the origin server or that set in cache rules on CDN.
    **Constraints**
    N/A
    **Range**
    - **on**: CDN PoPs use the TTL set on the origin server.
    - **off**: CDN PoPs use the TTL set in cache rules.
    - **min_ttl**: CDN PoPs use the shorter TTL between the TTL set on the origin server and that in cache rules.
    
    **Default Value**
    off
  --configs.cache_rules.[N].force_cache
    optional    string    body    **Definition**
    Forcible cache. Specify whether CDN PoP cache ignores the **no-cache**, **private**, and **no-store** fields in the **Cache-Control** response header sent from the origin server.
    **Constraints**
    Forcible cache is used together with cache TTL source. For details about the restrictions and configuration effect, see section "PoP Cache Rules" in the *User Guide* of CDN.
    **Range**
    - **on**: enabled
    - **off**: disabled
    
    **Default Value**
    off
  --configs.cache_rules.[N].match_type
    optional    string    body    **Definition**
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
  --configs.cache_rules.[N].match_value
    optional    string    body    **Definition**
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
  --configs.cache_rules.[N].priority
    optional    integer    body    **Definition**
    Cache rule priority. A larger value indicates a higher priority.
    **Constraints**
    The priority of a rule must be unique.
    **Range**
    1 to 1000
    **Default Value**
    N/A
  --configs.cache_rules.[N].stale_while_revalidate
    optional    string    body    **Definition**
    If the Cache-Control on your origin server includes stale-while-revalidate=*** (specific duration), you can enable this SWR feature on CDN. This allows clients to use stale resources cached on CDN PoPs, as long as the specified SWR duration has not elapsed. At the same time, CDN pulls and caches the latest resources from the origin server to serve future user requests.
    **Constraints**
    N/A
    **Range**
    - **on**: enabled
    - **off**: disabled
    
    **Default Value**
    **off**: disabled
  --configs.cache_rules.[N].ttl
    optional    integer    body    **Definition**
    TTL of a resource cached on CDN PoPs. The unit is specified by **ttl_unit**.
    **Constraints**
    The maximum cache TTL is 365 days.
    **Range**
    N/A
    **Default Value**
    0
  --configs.cache_rules.[N].ttl_unit
    optional    string    body    **Definition**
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
  --configs.cache_rules.[N].url_parameter_type
    optional    string    body    **Definition**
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
  --configs.cache_rules.[N].url_parameter_value
    optional    string    body    **Definition**
    URL parameters.
    **Constraints**
    - Enter up to 30 parameters.
    - Separate parameters by commas (,) or semicolons (;).
    - This parameter is mandatory when **url_parameter_type** is set to **del_params** or **reserve_params**.
    
    **Range**
    N/A
    **Default Value**
    N/A
  --configs.cache_url_parameter_filter.type
    optional    string    body    Operation type of caching URL parameters.
    - **full_url**: Cache all parameters.
    - **ignore_url_params**: Ignore all parameters.
    - **del_params**: Ignore specific URL parameters.
    - **reserve_params**: Retain specific URL parameters.
      > The following parameters of this API are adjusted:
      > - Replaced **del_args** with **del_params**.
      > - Replaced **reserve_args** with **reserve_params**.
  --configs.cache_url_parameter_filter.value
    optional    string    body    Parameter values.
  --configs.client_cert.hosts
    optional    string    body    **Definition**
    Domain names specified in the client CA certificate.
    **Constraints**
    - Leaving this parameter blank allows requests from all clients that hold the CA certificate.
    - Up to 100 domain names can be configured.
    - Domain names must be separated with commas (,) or vertical bars (|).
    
    **Range**
    N/A
    **Default Value**
    N/A
  --configs.client_cert.sm_cert_hosts
    optional    string    body    **Definition**
    Domain names that clients are allowed to access using the Chinese (SM) certificate.
    **Constraints**
    - This parameter is available when the Chinese (SM) certificate feature is enabled.
    - Up to 100 domain names can be configured.
    - Domain names must be separated with commas (,) or vertical bars (|).
    
    **Range**
    N/A
    **Default Value**
    N/A
  --configs.client_cert.sm_trusted_certs.[N].trusted_cert
    optional    string    body    **Definition**
    Content of the client CA certificate.
    **Constraints**
    Only the PEM format is supported.
    **Range**
    N/A
  --configs.client_cert.status
    optional    string    body    **Definition**
    Client certificate status.
    **Constraints**
    N/A
    **Range**
    - **on**: enabled
    - **off**: disabled
    
    **Default Value**
    N/A
  --configs.client_cert.trusted_cert
    optional    string    body    **Definition**
    Content of the client CA certificate.
    **Constraints**
    Only the PEM format is supported.
    **Range**
    N/A
    **Default Value**
    N/A
  --configs.client_cert.trusted_certs.[N].trusted_cert
    optional    string    body    **Definition**
    Content of the client CA certificate.
    **Constraints**
    Only the PEM format is supported.
    **Range**
    N/A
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
  --configs.error_code_cache.[N].code
    optional    integer    body    **Definition**
    Error codes to cache.
    **Constraints**
    N/A
    **Range**
    - 3*xx*: 301 and 302
    - 4*xx*: 400, 401, 403, 404, 405, 407, 414, 416, 424, and 451
    - 5*xx*: 500, 501, 502, 503, 504, 509, and 514
    
    **Default Value**
    N/A
  --configs.error_code_cache.[N].ttl
    optional    integer    body    **Definition**
    Error code cache TTL.
    **Constraints**
    N/A
    **Range**
    0 to 31536000, in seconds.
    > The cache TTL of 3*XX* or 416 status codes ranges from 0s to 20s.
    
    **Default Value**
    N/A
  --configs.error_code_redirect_rules.[N].error_code
    optional    integer    body    **Definition**
    Redirection error code.
    **Constraints**
    N/A
    **Value Range**
    - 4xx: 400, 403, 404, 405, 414, 416, and 451
    - 5xx: 500, 501, 502, 503, and 504
    
    **Default Value**
    N/A
  --configs.error_code_redirect_rules.[N].execution_mode
    optional    string    body    **Definition**
    Action.
    **Constraints**
    N/A
    **Value Range**
    - break: If the error code matches the current configuration, the request will be redirected to the destination URL. Once this rule is executed, any remaining configured rules will be skipped and will no longer be matched.
    - redirect: If the error code matches the current configuration, the request will be redirected to the destination URL. Once this rule is executed, the system will continue to match the remaining configured rules if they exist.
    
    **Default Value**
    N/A
  --configs.error_code_redirect_rules.[N].target_code
    optional    integer    body    **Definition**
    Redirection status code.
    **Constraints**
    This parameter is mandatory when xecution_mode is set to redirect.
    **Value Range**
    - 301
    - 302
    
    **Default Value**
    N/A
  --configs.error_code_redirect_rules.[N].target_link
    optional    string    body    **Definition**
    Destination URL.
    **Constraints**
    If execution_mode is set to Break, full path matching is used. You can enter a destination URL that starts with a slash (/) and contains a maximum of 512 characters, for example, /errorcode.html.
    If execution_mode is set to Redirect, the URL must start with http:// or https:// and contain a maximum of 512 characters, including the complete domain name and path, for example, http://example.com/errorcode.html.
    **Value Range**
    N/A
    **Default Value**
    N/A
  --configs.flexible_origin.[N].back_sources.[N].host_name
    optional    string    body    **Definition**
    Host header.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    Acceleration domain name.
  --configs.flexible_origin.[N].back_sources.[N].http_port
    optional    integer    body    **Definition**
    HTTP port.
    **Constraints**
    N/A
    **Range**
    1 to 65535
    **Default Value**
    80
  --configs.flexible_origin.[N].back_sources.[N].https_port
    optional    integer    body    **Definition**
    HTTPS port.
    **Constraints**
    N/A
    **Range**
    1 to 65535
    **Default Value**
    443
  --configs.flexible_origin.[N].back_sources.[N].ip_or_domain
    optional    string    body    **Definition**
    IP address or domain name of the origin server.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --configs.flexible_origin.[N].back_sources.[N].obs_bucket_type
    optional    string    body    **Definition**
    OBS bucket type.
    **Constraints**
    N/A
    **Range**
    - **private**: private bucket
    - **public**: public bucket
    
    **Default Value**
    public
  --configs.flexible_origin.[N].back_sources.[N].origin_protocol
    optional    string    body    **Definition**
    Request protocol for CDN origin pull.
    **Constraints**
    N/A
    **Range**
    - **follow**: same as user
    - **http**: HTTP
    - **https**: HTTPS
    
    **Default Value**
    http
  --configs.flexible_origin.[N].back_sources.[N].sources_type
    optional    string    body    **Definition**
    Origin server type.
    **Constraints**
    N/A
    **Range**
    - **ipaddr**: IP address
    - **domain**: origin server domain name
    - **obs_bucket**: OBS bucket domain name
    
    **Default Value**
    N/A
  --configs.flexible_origin.[N].match_pattern
    optional    string    body    **Definition**
    URI match rule.
    **Constraints**
    When **match_type** is set to **file_extension**:
      - All file types are supported.
      - A file type must start with a period (.). File types must be separated with semicolons (;).
      - Up to 20 file types are supported.
    
    When **match_type** is set to **file_path**:
      - A directory must start with a slash (/).
      - Directories must be separated with semicolons (;).
      - Up to 20 directories are supported.
    
    If **match_type** is set to **all**, this parameter is left blank.
    
    > File types are case-sensitive.
    
    **Range**
    1 to 512 characters
    **Default Value**
    N/A
  --configs.flexible_origin.[N].match_type
    optional    string    body    **Definition**
    URI match mode.
    **Constraints**
    N/A
    **Range**
    - **file_extension**: file name extension
    - **file_path**: directory
    - **all**: all files
    
    **Default Value**
    N/A
  --configs.flexible_origin.[N].priority
    optional    integer    body    **Definition**
    Priority
    > A larger value indicates a higher priority.
    
    **Constraints**
    N/A
    **Range**
    1 to 1000
    **Default Value**
    N/A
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
  --configs.force_redirect.redirect_code
    optional    integer    body    Redirect status code 301 or 302.
  --configs.force_redirect.status
    optional    string    body    Whether force redirect is enabled. (**on**: enabled; **off** disabled).
  --configs.force_redirect.type
    optional    string    body    Force redirect type. (**http**: force redirect to HTTP; **https**: force redirect to HTTPS).
  --configs.hsts.include_subdomains
    optional    string    body    Whether subdomain names are included. The options are **on** (included) and **off** (not included).
     > This parameter is mandatory when the status is set to **on**.
  --configs.hsts.max_age
    optional    integer    body    Expiration time, that is, the TTL of the response header **Strict-Transport-Security** on the client. Unit: second. Value range: 0 to 63,072,000.
     > This parameter is mandatory when the status is set to **on**.
  --configs.hsts.status
    optional    string    body    Status. The options are **on** (enabled) and **off** (disabled).
  --configs.http_response_header.[N].action
    optional    string    body    Operation type of the HTTP response header. The value can be **set** or **delete**.
  --configs.http_response_header.[N].name
    optional    string    body    HTTP response header. Possible values: **Content-Disposition**, **Content-Language**, **Access-Control-Allow-Origin**, **Access-Control-Allow-Methods**, **Access-Control-Max-Age**, **Access-Control-Expose-Headers**, or custom headers. A header contains 1 to 100 characters, including letters, digits, and hyphens (-), and starts with a letter.
  --configs.http_response_header.[N].value
    optional    string    body    Value of the HTTP response header. A value contains 1 to 256 characters, including letters, digits, and special characters (.-_*#!%&+|^~'"/:;,=@?).
  --configs.https.certificate_name
    optional    string    body    Certificate name, which contains 3 to 64 characters.
     > This parameter is mandatory when a certificate is configured.
  --configs.https.certificate_source
    optional    integer    body    Certificate source. **0** indicates your own certificate.**2**: SCM certificate.
     > This parameter is mandatory when a certificate is configured.
  --configs.https.certificate_type
    optional    string    body    Certificate type. **server**: international certificate; **server_sm**: Chinese (SM2) certificate.
  --configs.https.certificate_value
    optional    string    body    Content of the certificate used by the HTTPS protocol. This parameter is mandatory when a certificate is configured.
     > The value must be PEM encoded.
  --configs.https.certificates.[N].certificate_name
    optional    string    body    Certificate name, which contains 3 to 64 characters.
  --configs.https.certificates.[N].certificate_source
    optional    integer    body    Certificate source. **0**: your own certificate. **2**: SCM certificate.
  --configs.https.certificates.[N].certificate_type
    optional    string    body    Certificate type. **server**: international certificate; **server_sm**: Chinese (SM2) certificate.
  --configs.https.certificates.[N].certificate_value
    optional    string    body    Certificate used by the HTTPS protocol.
     > The value must be PEM encoded.
  --configs.https.certificates.[N].enc_certificate_value
    optional    string    body    Encryption certificate. This parameter is mandatory for a Chinese (SM2) certificate.
     > The value must be PEM encoded.
  --configs.https.certificates.[N].enc_private_key
    optional    string    body    Encryption private key. This parameter is mandatory for a Chinese (SM2) certificate.
     > The value must be PEM encoded.
  --configs.https.certificates.[N].private_key
    optional    string    body    Private key used by the HTTPS protocol.
     > The value must be PEM encoded.
  --configs.https.certificates.[N].scm_certificate_id
    optional    string    body    SCM certificate ID.
  --configs.https.enc_certificate_value
    optional    string    body    Encryption certificate. This parameter is mandatory for a Chinese (SM2) certificate.
     > The value must be PEM encoded.
  --configs.https.enc_private_key
    optional    string    body    Encryption private key. This parameter is mandatory for a Chinese (SM2) certificate.
     > The value must be PEM encoded.
  --configs.https.http2_status
    optional    string    body    Whether HTTP/2 is used. Possible values: **on** (yes) and **off** (no).
     > Default value: **off**. When **https_status** is set to **off**, this parameter does not take effect.
  --configs.https.https_status
    optional    string    body    Whether HTTPS is enabled. Possible values: **on** (enabled) and **off** (disabled).
  --configs.https.ocsp_stapling_status
    optional    string    body    Whether Online Certificate Status Protocol (OCSP) stapling is enabled. Possible values: **on** (yes) and **off** (no).
  --configs.https.private_key
    optional    string    body    Private key used by the HTTPS protocol. This parameter is mandatory when a certificate is configured.
     > The value must be PEM encoded.
  --configs.https.scm_certificate_id
    optional    string    body    SCM certificate ID.
  --configs.https.tls_version
    optional    string    body    Transport Layer Security (TLS).
    Currently, TLS 1.0, TLS 1.1, TLS 1.2, and TLS 1.3 are supported. By default, TLS 1.1, TLS 1.2, and TLS 1.3 are enabled. At least one version must be enabled.
     > 1. A single version or consecutive versions must be enabled. For example, you cannot enable TLS 1.0 and TLS 1.2 but disable TLS 1.1.
     > 2. Versions are separated by commas (,), for example, **TLSv1.1,TLSv1.2**.
  --configs.https_tls_version.cipher_suite
    optional    string    body    **Definition**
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
  --configs.https_tls_version.cipher_suite_group
    optional    string    body    **Definition**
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
  --configs.https_tls_version.tls_version
    optional    string    body    **Definition**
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
  --configs.ip_filter.type
    optional    string    body    IP ACL type. **off**: Disable the IP ACL. **black**: IP address blacklist. **white**: IP address whitelist.
  --configs.ip_filter.value
    optional    string    body    IP address blacklist or whitelist. This parameter is optional when **type** is set to **off**. A list contains up to 500 IP addresses and subnets, which are separated by commas (,). IPv6 addresses are supported. Duplicate IP addresses and IP address segments will be removed. Addresses with wildcard characters are not supported, for example, 192.168.0.*.
  --configs.ip_frequency_limit.qps
    optional    integer    body    Access threshold, in times/second. The value ranges from 1 to 100,000.
     > This parameter is mandatory when IP access frequency is enabled.
  --configs.ip_frequency_limit.status
    optional    string    body    Status. The options are **on** (enabled) and **off** (disabled).
  --configs.ipv6_accelerate
    optional    integer    body    **Definition**
    Whether to enable IPv6 to allow clients to access CDN using IPv6.
    **Constraints**
    N/A
    **Range**
    - **1**: enabled
    - **0**: disabled
    
    **Default Value**
    N/A
  --configs.origin_follow302_status
    optional    string    body    **Definition**
    Whether to enable redirect from origin. If the origin server uses 301/302 redirection, CDN PoPs redirect to the address specified in a 301/302 response, cache the resource, and return it to the user.
    **Constraints**
    N/A
    **Range**
    - **on**: enabled
    - **off**: disabled
    
    **Default Value**
    N/A
  --configs.origin_protocol
    optional    string    body    **Definition**
    Request protocol for CDN origin pull.
    **Constraints**
    N/A
    **Range**
    - **follow**: same as user
    - **http**: HTTP
    - **https**: HTTPS
    
    **Default Value**
    http
  --configs.origin_range_status
    optional    string    body    **Definition**
    Range requests for origin pull. A range request allows the origin server to send data of a specific range to a CDN PoP based on the range information in the HTTP request header.
    **Constraints**
    To enable range requests for origin pull, the origin server must support range requests, that is, requests with the **Range** field in the headers. Otherwise, origin pull may fail.
    **Range**
    - **on**: enabled
    - **off**: disabled
    
    **Default Value**
    N/A
  --configs.origin_receive_timeout
    optional    integer    body    **Definition**
    Timeout interval for CDN PoP origin pull. If this time expires, origin pull fails.
    **Constraints**
    N/A
    **Range**
    5 to 300, in seconds
    **Default Value**
    N/A
  --configs.origin_request_header.[N].action
    optional    string    body    Operation type of the retrieval request header. Possible values: **delete** and **set**. A request header field can only be deleted or set. **set**: If the header does not exist in the original retrieval request, add the header before setting its value.
  --configs.origin_request_header.[N].name
    optional    string    body    Name of a retrieval request header. It contains 1 to 64 characters, including letters, digits, and hyphens (-).
  --configs.origin_request_header.[N].value
    optional    string    body    Value of the retrieval request header. This parameter is optional for the delete operation. The value contains 1 to 512 characters. Variables, for example, *$client_ip* and *$remote_port*, are not supported.
  --configs.origin_request_url_rewrite.[N].match_type
    optional    string    body    **Definition**
    Match type.
    **Constraints**
    N/A
    **Range**
    - **all**: all files
    - **file_path**: URI path
    - **wildcard**: wildcard
    - **full_path**: full path
    
    **Default Value**
    N/A
  --configs.origin_request_url_rewrite.[N].priority
    optional    integer    body    **Definition**
    Priority of the origin URL rewrite rule.
    > A larger value indicates a higher priority. CDN applies the URL rewrite rule with the highest priority.
    
    **Constraints**
    - The priority of a rule must be unique.
    - The priority cannot be empty.
    
    **Range**
    1 to 1000
    **Default Value**
    N/A
  --configs.origin_request_url_rewrite.[N].source_url
    optional    string    body    **Definition**
    URI to rewrite.
    **Constraints**
    If the match mode is set to all files, this parameter cannot be configured.
    **Range**
    - The value can contain 1 to 512 characters.
    - Wildcards (\*) are supported. Example, **/test/\*/\*.mp4**.
    - A URI starts with a slash (/) and does not contain **http://**, **https://**, or the domain name.
    
    **Default Value**
    N/A
  --configs.origin_request_url_rewrite.[N].target_url
    optional    string    body    **Definition**
    URI after rewrite.
    **Constraints**
    **Range**
    - The value can contain 1 to 256 characters.
    - A URI starts with a slash (/) and does not contain **http://**, **https://**, or the domain name.
    
    > The *n*th wildcard (\*) field can be captured by $*n*, where *n* = 1, 2, 3, .... Example: **/newtest/$1/$2.jpg**.
    
    **Default Value**
    N/A
  --configs.quic.status
    optional    string    body    Status. The options are **on** (enabled) and **off** (disabled).
  --configs.referer.include_empty
    optional    boolean    body    Whether a blank referer is included. A referer blacklist including blank referers indicates that requests without any referers are not allowed to access. A referer whitelist including blank referers indicates that requests without any referers are allowed to access. Default value: **false**.
  --configs.referer.type
    optional    string    body    Referer validation type. **off**: Disable referer validation. **black**: referer blacklist. **white**: referer whitelist.
  --configs.referer.value
    optional    string    body    Domain names or IP addresses, which are separated by commas (,). Wildcard domain names and domain names with port numbers are supported. Enter up to 500 domain names and IP addresses. The port number ranges from 1 to 65535.
  --configs.remark
    optional    string    body    **Definition**
    Domain name remarks.
    **Constraints**
    N/A
    **Range**
    0 to 10,000 characters
    **Default Value**
    N/A
  --configs.remote_auth.remote_auth_rules.add_custom_args_rules.[N].key
    optional    string    body    Parameter.
  --configs.remote_auth.remote_auth_rules.add_custom_args_rules.[N].type
    optional    string    body    Type. The options are **custom_var** (custom) and **nginx_preset_var** (preset). Set this parameter to **custom_var**.
  --configs.remote_auth.remote_auth_rules.add_custom_args_rules.[N].value
    optional    string    body    Value.
  --configs.remote_auth.remote_auth_rules.add_custom_headers_rules.[N].key
    optional    string    body    Parameter.
  --configs.remote_auth.remote_auth_rules.add_custom_headers_rules.[N].type
    optional    string    body    Type. The options are **custom_var** (custom) and **nginx_preset_var** (preset). Set this parameter to **custom_var**.
  --configs.remote_auth.remote_auth_rules.add_custom_headers_rules.[N].value
    optional    string    body    Value.
  --configs.remote_auth.remote_auth_rules.auth_failed_status
    optional    string    body    Status code returned by the remote authentication server to CDN nodes when authentication fails. Value range: 4*xx* and 5*xx*.
  --configs.remote_auth.remote_auth_rules.auth_server
    optional    string    body    Address of a reachable server.
    The URL must include http:// or https://. The address cannot be a local address such as localhost or 127.0.0.1.
    The address cannot be an acceleration domain name added on CDN.
  --configs.remote_auth.remote_auth_rules.auth_success_status
    optional    string    body    Status code returned by the remote authentication server to CDN nodes when authentication is successful. Value range: 2*xx* and 3*xx*.
  --configs.remote_auth.remote_auth_rules.file_type_setting
    optional    string    body    **all**: Requests for all files are authenticated.
    **specific_file**: Requests for files of specific types are authenticated. Example: **jpg|MP4**
    File types are case insensitive. For example, **jpg** and **JPG** indicate the same file type. File types are separated by vertical bars (|).
  --configs.remote_auth.remote_auth_rules.request_method
    optional    string    body    Request method supported by the authentication server. GET, POST, and HEAD are supported.
  --configs.remote_auth.remote_auth_rules.reserve_args
    optional    string    body    This parameter is mandatory when **reserve_args_setting** is set to **reserve_specific_args**. In other cases, this parameter is left blank. Parameters are separated by vertical bars (|), for example, **key1|key2**.
  --configs.remote_auth.remote_auth_rules.reserve_args_setting
    optional    string    body    Parameters that need to be authenticated in user requests. The options are **reserve_all_args** (retain all URL parameters), **reserve_specific_args** (retain specified URL parameters), and **ignore_all_args** (ignore all URL parameters).
  --configs.remote_auth.remote_auth_rules.reserve_headers
    optional    string    body    This parameter is mandatory when **reserve_headers_setting** is set to **reserve_specific_headers**. In other cases, this parameter is left blank. Request headers are separated by vertical bars (|), for example, **key1|key2**.
  --configs.remote_auth.remote_auth_rules.reserve_headers_setting
    optional    string    body    Headers to be authenticated in user requests. The options are **reserve_all_headers** (retain all request headers), **reserve_specific_headers** (retain specified request headers), and **ignore_all_headers** (ignore all request headers).
  --configs.remote_auth.remote_auth_rules.response_status
    optional    string    body    Status code returned by CDN nodes to users when authentication fails. Value range: 2*xx*, 3*xx*, 4*xx*, and 5*xx*.
  --configs.remote_auth.remote_auth_rules.specified_file_type
    optional    string    body    The value contains up to 512 characters. This parameter is mandatory when **file_type_setting** is set to **specific_file**. In other cases, this parameter is left blank.
    The value contains letters and digits. File types are separated by vertical bars (|), for example, **jpg|mp4**. This field is verified only when it is mandatory.
  --configs.remote_auth.remote_auth_rules.timeout
    optional    integer    body    Duration from the time when a CDN node forwards an authentication request to the time when the CDN node receives the result returned by the remote authentication server. Enter **0** or a value ranging from 50 to 3000. The unit is millisecond.
  --configs.remote_auth.remote_auth_rules.timeout_action
    optional    string    body    How CDN nodes process a user request after authentication times out.
    **pass**: The user request is allowed and the corresponding resource is returned after the authentication times out.
    **forbid**: The user request is rejected after the authentication times out and the configured status code is returned to the user.
  --configs.remote_auth.remote_authentication
    optional    string    body    Whether remote authentication is enabled. The options are **on** (enabled) and **off** (disabled).
  --configs.request_limit_rules.[N].limit_rate_after
    optional    integer    body    **Definition**
    Rate limit condition.
    > For example, **type=size,limit_rate_after=50** indicates that the speed is limited to the value of **limit_rate_value** after 50 bytes are transmitted.
    
    **Constraints**
    N/A
    **Range**
    0 to 1073741824, in bytes.
    **Default Value**
    N/A
  --configs.request_limit_rules.[N].limit_rate_value
    optional    integer    body    **Definition**
    Rate limit, that is, the maximum access speed after the rate limit is reached.
    **Constraints**
    N/A
    **Range**
    0 to 104857600, in bytes per second.
    **Default Value**
    N/A
  --configs.request_limit_rules.[N].limit_time
    optional    string    body    **Definition**
    Periods when the rate is limited.
    **Constraints**
    - Periods are in the 24-hour clock. Period format: HHMM-HHMM (in UTC+08:00).
    - Separate periods by commas (,). Example: **0100-0200,2200-2300**.
    - Enter up to 10 periods.
    
    **Range**
    N/A
    **Default Value**
    0000-2400
  --configs.request_limit_rules.[N].match_type
    optional    string    body    **Definition**
    Match type.
    **Constraints**
    N/A
    **Range**
    - **all**: all files
    - **catalog**: directory
    
    **Default Value**
    N/A
  --configs.request_limit_rules.[N].match_value
    optional    string    body    **Definition**
    Match type value.
    **Constraints**
    - When **match_type** is set to **all**, leave this parameter empty.
    - When **match_type** is set to **catalog**, the value is a directory address starting with a slash (/), for example, **/test**.
    - This parameter is mandatory when **match_type** is set to **catalog**.
    
    **Range**
    N/A
    **Default Value**
    N/A
  --configs.request_limit_rules.[N].priority
    optional    integer    body    **Definition**
    Priority
    > A larger value indicates a higher priority.
    
    **Constraints**
    The priority of a rule must be unique.
    **Range**
    1 to 1000
    **Default Value**
    N/A
  --configs.request_limit_rules.[N].status
    optional    string    body    **Definition**
    Whether to enable request rate limiting.
    - This parameter is used in earlier APIs and will be deprecated.
    
    **Constraints**
    - If **request_limit_rules** is left blank, request rate limiting is disabled.
    - The value can only be **on**. **off** is invalid.
    
    **Range**
    **on**
    **Default Value**
    N/A
  --configs.request_limit_rules.[N].type
    optional    string    body    **Definition**
    Rate limit mode.
    **Constraints**
    Currently, only rate limit by traffic is supported. This parameter can only be set to **size**.
    **Range**
    N/A
    **Default Value**
    N/A
  --configs.request_url_rewrite.[N].condition.match_type
    optional    string    body    **Definition**
    Match type.
    **Constraints**
    N/A
    **Range**
    - **catalog**: The rule is executed for files in the specified directory.
    - **full_path**: The rule is executed for the file under the specified path.
    - **home_page**: The rule is executed when the homepage of the domain name is visited.
    - **regex**: The rule is executed when the characters in the client request URL match the regular expression.
    
    **Default Value**
    N/A
  --configs.request_url_rewrite.[N].condition.match_value
    optional    string    body    **Definition**
    Match content.
    **Constraints**
    - When **match_type** is set to **catalog**, the value of this parameter is a list of up to 20 directories. A directory starts with a slash (/). Directories are separated by commas (,). Example: **/test/folder01,/test/folder02**.
    - When **match_type** is set to **full_path**, the value of this parameter is a full path. A full path starts with a slash (/) and supports wildcard characters (\*). A rule can contain only one full path. Example: **/test/index.html** or **/test/\*.jpg**.
    
    **Range**
    N/A
    **Default Value**
    N/A
  --configs.request_url_rewrite.[N].condition.priority
    optional    integer    body    **Definition**
    Priority of the access URL rewrite rule.
    > A larger value indicates a higher priority.
    
    **Constraints**
    The priority of a rule must be unique.
    **Range**
    1 to 1000
    **Default Value**
    N/A
  --configs.request_url_rewrite.[N].execution_mode
    optional    string    body    Execution rule.
      - **redirect**: If the requested URL matches this rule, the request is redirected to the target URL. After this rule is executed, if other rules exist, CDN continues to execute these rules.
      - **break**: If the requested URL matches this rule, the request is redirected to the target URL. After this rule is executed, CDN does not execute any other rules and returns status code 200. You cannot set the redirection host or status code.
  --configs.request_url_rewrite.[N].redirect_host
    optional    string    body    Domain name to which client requests are redirected.
      > By default, the acceleration domain name is used.
      > The value contains 1 to 255 characters and starts with **http://** or **https://**, for example, **http://www.example.com**.
  --configs.request_url_rewrite.[N].redirect_status_code
    optional    integer    body    Redirect status code. 301, 302, 303, and 307 are supported.
  --configs.request_url_rewrite.[N].redirect_url
    optional    string    body    Redirect URL. A URL starts with a slash (/) and does not contain **http://**, **https://**, or the domain name. Example: **/test/index.html**.
      - When the match type is set to full path, the wildcard (\*) can be captured by **$1**. For example, if the content is **/test/\*.jpg** and the redirection URL is **/newtest/$1.jpg**, when a user requests **/test/11.jpg**, **$1** is replaced by **11**, so the requested URL after redirection is **/newtest/11.jpg**.
  --configs.service_area
    optional    string    body    **Definition**
    Service area of the acceleration domain name. Client access requests are scheduled to CDN PoPs in the service area. You can select a proper area based on your user location.
    **Constraints**
    - Currently, the service area cannot be changed between **mainland_china** and **outside_mainland_china**.
    - If the service area is changed to **mainland_china** or **global**, the domain name must be licensed by the MIIT.
    
    **Range**
    - **mainland_china**: Chinese mainland.
    - **global**: global.
    - **outside_mainland_china**: outside the Chinese mainland.
    
    **Default Value**
    N/A
  --configs.slice_etag_status
    optional    string    body    **Definition**
    Whether to verify the ETag during origin pull. After this function is enabled, when a user requests a cached content from a PoP again, the ETag value is added for determining whether the cache expires.
    **Constraints**
    N/A
    **Range**
    - **on**: enabled
    - **off**: disabled
    
    **Default Value**
    N/A
  --configs.sni.server_name
    optional    string    body    Origin domain name to be accessed when CDN pulls origin content, for example, **test.example.com**.
    > 1. This parameter is mandatory when origin SNI is enabled.
    > 2. Wildcard domain names are not supported. Only letters, digits, hyphens (-), and periods (.) are supported.
  --configs.sni.status
    optional    string    body    Origin SNI status. Possible values: **on** (enabled) and **off** (disabled).
  --configs.sources.[N].bucket_access_key
    optional    string    body    **Definition**
    Access key ID (AK) for accessing the third-party bucket.
    **Constraints**
    Mandatory when the origin server is a third-party bucket.
    **Range**
    N/A
    **Default Value**
    N/A
  --configs.sources.[N].bucket_name
    optional    string    body    **Definition**
    Name of the third-party bucket.
    **Constraints**
    Mandatory when the origin server is a third-party bucket.
    **Range**
    N/A
    **Default Value**
    N/A
  --configs.sources.[N].bucket_region
    optional    string    body    **Definition**
    Region of the third-party bucket.
    **Constraints**
    Mandatory when the origin server is a third-party bucket.
    **Range**
    N/A
    **Default Value**
    N/A
  --configs.sources.[N].bucket_secret_key
    optional    string    body    **Definition**
    Secret access key (SK) for accessing the third-party bucket.
    **Constraints**
    Mandatory when the origin server is a third-party bucket.
    **Range**
    N/A
    **Default Value**
    N/A
  --configs.sources.[N].host_name
    optional    string    body    **Definition**
    Host header.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    Acceleration domain name.
  --configs.sources.[N].http_port
    optional    integer    body    **Definition**
    HTTP port.
    **Constraints**
    N/A
    **Range**
    1 to 65535
    **Default Value**
    80
  --configs.sources.[N].https_port
    optional    integer    body    **Definition**
    HTTPS port.
    **Constraints**
    N/A
    **Range**
    1 to 65535
    **Default Value**
    443
  --configs.sources.[N].obs_bucket_type
    optional    string    body    **Definition**
    OBS pull authentication status. This function applies when an OBS bucket is used as an origin server. Enable the function if access to the bucket requires authentication. In this way, CDN PoPs carry the authentication information during origin pull. If the information does not match the OBS bucket, origin pull fails, preventing unauthorized traffic theft.
    **Constraints**
    Mandatory when the origin server is an OBS bucket.
    **Range**
    - **private**: enabled
    - **public**: disabled
    
    **Default Value**
    public
  --configs.sources.[N].obs_web_hosting_status
    optional    string    body    **Definition**
    Whether to enable static website hosting. If your origin server is an OBS bucket with static website hosting configured on OBS, enable this function on CDN to allow clients to access hosted static websites.
    > After this function is enabled, CDN adds the **website** field to the bucket (origin server) address. If the address already contains this field, this parameter does not take effect.
    **Constraints**
    - This parameter is mandatory when the origin server type is **obs_bucket**.
    - This function can be enabled only when static website hosting has been enabled for the OBS bucket (origin server). Otherwise, services will be affected.
    
    **Range**
    - **on**: enabled
    - **off**: disabled
    
    **Default Value**
    N/A
  --configs.sources.[N].origin_addr
    optional    string    body    **Definition**
    IP address or domain name of the origin server.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --configs.sources.[N].origin_type
    optional    string    body    **Definition**
    Origin server type.
    **Constraints**
    N/A
    **Range**
    - **ipaddr**: IP address
    - **domain**: origin server domain name
    - **obs_bucket**: OBS bucket domain name
    - **third_bucket**: third-party bucket. To use this type of origin servers, submit a service ticket.
    
    **Default Value**
    N/A
  --configs.sources.[N].priority
    optional    integer    body    **Definition**
    Origin server priority.
    **Constraints**
    N/A
    **Range**
    1 to 1000
    **Default Value**
    N/A
  --configs.sources.[N].weight
    optional    integer    body    **Definition**
    Weight.
    **Constraints**
    N/A
    **Range**
    1 to 100
    **Default Value**
    N/A
  --configs.url_auth.backup_key
    optional    string    body    Secondary key.
    The value contains 6 to 32 characters, including letters and digits.
  --configs.url_auth.expire_time
    optional    integer    body    Expiration time. The value ranges from 0 to 31536000, in seconds.
  --configs.url_auth.inherit_config.inherit_time_type
    optional    string    body    Time type of the files that inherits authentication settings.
    **sys_time**: current system time. **parent_url_time**: time when a user accesses the M3U8/MPD file.
     > This parameter is mandatory when authentication inheritance is enabled.
  --configs.url_auth.inherit_config.inherit_type
    optional    string    body    **Definition**
    Adds the authentication parameter to TS and MP4 files under M3U8/MPD index files, so that the files can be played after authentication succeeds.
    **Constraints**
    - Separate parameters by commas (,). Example: **m3u8,mpd**.
    - This parameter is mandatory when authentication inheritance is enabled.
    
    **Range**
    - **m3u8**
    - **mpd**
    
    **Default Value**
    N/A
  --configs.url_auth.inherit_config.status
    optional    string    body    Whether to enable authentication inheritance. The options are **on** (enabled) and **off** (disabled).
  --configs.url_auth.key
    optional    string    body    Signing key.
    The value contains 6 to 32 characters, including letters and digits.
  --configs.url_auth.match_rule
    optional    string    body    Rules for matching files to authenticate. This parameter is left blank when **match_type** is set to **all**. When **match_type** is set to **include_file_extension** or **exclude_file_extension**, enter the file name extensions. Start an extension with a period (.) and separate multiple extensions by commas (,). Example: **.jpg,.zip,.exe**
  --configs.url_auth.match_type
    optional    string    body    Authentication scope.
    **all**: all files.
    **include_file_extension**: files with specified extensions.
    **exclude_file_extension**: files without specified extensions.
  --configs.url_auth.sign_arg
    optional    string    body    Authentication parameter. The value contains 1 to 100 characters, including letters, digits, and underscores (_). The value cannot start with a digit.
  --configs.url_auth.sign_method
    optional    string    body    Encryption algorithm.
    The value can be **md5** or **sha256**.
  --configs.url_auth.status
    optional    string    body    Whether URL validation is enabled. The options are **on** (enabled) and **off** (disabled).
  --configs.url_auth.time_arg
    optional    string    body    Time parameter name, which is optional when **type** is set to **type_c2**. The name contains 1 to 100 characters. It must start with a letter and can contain letters, digits, and underscores (_). The default time parameter of the signing method C2 is **timestamp**.
  --configs.url_auth.time_format
    optional    string    body    Time format.
    **dec**: decimal.
    **hex**: hexadecimal.
    Method A supports only the decimal format.
    Method B supports only the decimal format.
    Method C1 supports only the hexadecimal format.
    Method C2 supports both decimal and hexadecimal formats.
  --configs.url_auth.type
    optional    string    body    Authentication method.
    **type_a**: method A.
    **type_b**: method B.
    **type_c1**: method C1.
    **type_c2**: method C2.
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
  --configs.video_seek.enable_flv_by_time_seek
    optional    boolean    body    Time-based FLV seek status.
    **true**: enabled; **false**: disabled.
  --configs.video_seek.enable_video_seek
    optional    boolean    body    Video seek status.
    **true**: enabled; **false**: disabled.
     > When this parameter is set to **false**, the API for querying domain name configuration does not return the video seek setting information.
  --configs.video_seek.end_parameter
    optional    string    body    URL parameter indicating the start position of the offset. The value contains up to 64 characters.
  --configs.video_seek.start_parameter
    optional    string    body    URL parameter indicating the start position of the offset. The value contains up to 64 characters.
  --configs.websocket.status
    optional    string    body    Status.
    **on**: enabled; **off**: disabled.
  --configs.websocket.timeout
    optional    integer    body    Timeout interval for responses from the origin server. The value ranges from 1 to 300, in seconds.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN UpdateDomainFullConfig/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN UpdateDomainFullConfig/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "configs": {
      "access_area_filter": [
        {
          "area": "CN_IN,AF",
          "content_type": "file_directory",
          "content_value": "/test/folder01,/test/folder02",
          "exception_ip": "0.0.0.0",
          "type": "black"
        }
      ],
      "bandwidth_alarm_strategy": {
        "status": "string",
        "value": 0
      },
      "browser_cache_rules": [
        {
          "cache_type": "ttl",
          "condition": {
            "match_type": "full_path",
            "match_value": "/test/*.jpg",
            "priority": 10
          },
          "ttl": 20,
          "ttl_unit": "h"
        }
      ],
      "business_type": "web",
      "cache_rules": [
        {
          "follow_origin": "string",
          "force_cache": "string",
          "match_type": "string",
          "match_value": "string",
          "priority": 0,
          "stale_while_revalidate": "string",
          "ttl": 0,
          "ttl_unit": "string",
          "url_parameter_type": "string",
          "url_parameter_value": "string"
        }
      ],
      "cache_url_parameter_filter": {
        "type": "del_params",
        "value": "key1;key2"
      },
      "client_cert": {
        "hosts": "string",
        "sm_cert_hosts": "string",
        "sm_trusted_certs": [
          {
            "trusted_cert": "string"
          }
        ],
        "status": "string",
        "trusted_cert": "string",
        "trusted_certs": [
          {
            "trusted_cert": "string"
          }
        ]
      },
      "compress": {
        "compress_max_length": 0,
        "compress_min_length": 0,
        "file_type": "string",
        "status": "string",
        "type": "string"
      },
      "error_code_cache": [
        {
          "code": 403,
          "ttl": 60
        }
      ],
      "error_code_redirect_rules": [
        {
          "error_code": 400,
          "execution_mode": "redirect",
          "target_code": 301,
          "target_link": "https://www.example.com/error.html"
        }
      ],
      "flexible_origin": [
        {
          "back_sources": [
            {
              "host_name": "string",
              "http_port": 0,
              "https_port": 0,
              "ip_or_domain": "string",
              "obs_bucket_type": "string",
              "origin_protocol": "string",
              "sources_type": "string"
            }
          ],
          "match_pattern": "string",
          "match_type": "file_path",
          "priority": 1
        }
      ],
      "flow_limit_strategy": [
        {
          "alarm_percent_threshold": 0,
          "ban_time": 0,
          "item_type": "string",
          "limit_value": 0,
          "strategy_type": "string"
        }
      ],
      "force_redirect": {
        "redirect_code": 0,
        "status": "string",
        "type": "string"
      },
      "hsts": {
        "include_subdomains": "on",
        "max_age": 50,
        "status": "on"
      },
      "http_response_header": [
        {
          "action": "string",
          "name": "string",
          "value": "string"
        }
      ],
      "https": {
        "certificate_name": "string",
        "certificate_source": 0,
        "certificate_type": "string",
        "certificate_value": "string",
        "certificates": [
          {
            "certificate_name": "string",
            "certificate_source": 0,
            "certificate_type": "string",
            "certificate_value": "string",
            "enc_certificate_value": "string",
            "enc_private_key": "string",
            "private_key": "string",
            "scm_certificate_id": "string"
          }
        ],
        "enc_certificate_value": "string",
        "enc_private_key": "string",
        "http2_status": "string",
        "https_status": "string",
        "ocsp_stapling_status": "string",
        "private_key": "string",
        "scm_certificate_id": "string",
        "tls_version": "string"
      },
      "https_tls_version": {
        "cipher_suite": "string",
        "cipher_suite_group": "string",
        "tls_version": "string"
      },
      "ip_filter": {
        "type": "string",
        "value": "string"
      },
      "ip_frequency_limit": {
        "qps": 50,
        "status": "on"
      },
      "ipv6_accelerate": 0,
      "origin_follow302_status": "string",
      "origin_protocol": "string",
      "origin_range_status": "string",
      "origin_receive_timeout": 0,
      "origin_request_header": [
        {
          "action": "set",
          "name": "header",
          "value": "value"
        }
      ],
      "origin_request_url_rewrite": [
        {
          "match_type": "all",
          "priority": 1,
          "source_url": "string",
          "target_url": "string"
        }
      ],
      "quic": {
        "status": "on"
      },
      "referer": {
        "include_empty": true,
        "type": "string",
        "value": "string"
      },
      "remark": "test",
      "remote_auth": {
        "remote_auth_rules": {
          "add_custom_args_rules": [
            {
              "key": "string",
              "type": "string",
              "value": "string"
            }
          ],
          "add_custom_headers_rules": [
            {
              "key": "string",
              "type": "string",
              "value": "string"
            }
          ],
          "auth_failed_status": "string",
          "auth_server": "string",
          "auth_success_status": "string",
          "file_type_setting": "string",
          "request_method": "string",
          "reserve_args": "string",
          "reserve_args_setting": "string",
          "reserve_headers": "string",
          "reserve_headers_setting": "string",
          "response_status": "string",
          "specified_file_type": "string",
          "timeout": 0,
          "timeout_action": "string"
        },
        "remote_authentication": "string"
      },
      "request_limit_rules": [
        {
          "limit_rate_after": 1024,
          "limit_rate_value": 50,
          "limit_time": "1211-2400,2200-2400",
          "match_type": "all",
          "match_value": "/test",
          "priority": 50,
          "status": "string",
          "type": "size"
        }
      ],
      "request_url_rewrite": [
        {
          "condition": {
            "match_type": "full_path",
            "match_value": "/test/*.jpg",
            "priority": 10
          },
          "execution_mode": "redirect",
          "redirect_host": "http://www.example.com",
          "redirect_status_code": 301,
          "redirect_url": "/test/index.html"
        }
      ],
      "service_area": "mainland_china",
      "slice_etag_status": "string",
      "sni": {
        "server_name": "test.example.com",
        "status": "on"
      },
      "sources": [
        {
          "bucket_access_key": "string",
          "bucket_name": "string",
          "bucket_region": "string",
          "bucket_secret_key": "string",
          "host_name": "string",
          "http_port": 0,
          "https_port": 0,
          "obs_bucket_type": "string",
          "obs_web_hosting_status": "string",
          "origin_addr": "192.168.1.1",
          "origin_type": "ipaddr",
          "priority": 70,
          "weight": 50
        }
      ],
      "url_auth": {
        "backup_key": "string",
        "expire_time": 0,
        "inherit_config": {
          "inherit_time_type": "string",
          "inherit_type": "string",
          "status": "string"
        },
        "key": "string",
        "match_rule": "string",
        "match_type": "string",
        "sign_arg": "string",
        "sign_method": "string",
        "status": "string",
        "time_arg": "string",
        "time_format": "string",
        "type": "string"
      },
      "user_agent_filter": {
        "include_empty": true,
        "type": "string",
        "ua_list": [
          {}
        ],
        "value": "string"
      },
      "video_seek": {
        "enable_flv_by_time_seek": true,
        "enable_video_seek": true,
        "end_parameter": "string",
        "start_parameter": "string"
      },
      "websocket": {
        "status": "string",
        "timeout": 0
      }
    }
  },
  "path": {
    "domain_name": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN UpdateDomainFullConfig/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
