# ShowDomainFullConfig

This API is used to query the domain name configuration.
You can query the retrieval request header, HTTP header, URL validation, certificate, origin server, origin protocol, redirect retrieval, IPv6, smart compression, status code cache age, range-based retrieval, User-Agent access control list (ACL), retrieval request URL rewriting, custom error page, cache rule, IP address ACL, referer validation, force redirect .

- Service: CDN (CDN)
- API Version: v1
- Request: `GET /v1.1/cdn/configuration/domains/{{domain_name}}/configs`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_name
    required    string    path    Domain name.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
    The value **all** indicates all projects.
```

## Examples

```bash
hcloud CDN ShowDomainFullConfig/v1 --cli-profile=profileName --domain_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  configs.business_type
    string    Service type.
    - **web**: website acceleration.
    - **download**: file download acceleration.
    - **video**: on-demand service acceleration.
    - **wholesite**: whole site acceleration.
  configs.service_area
    string    Service area.
    - **mainland_china**: Chinese mainland.
    - **global**: global.
    - **outside_mainland_china**: outside the Chinese mainland.
  configs.remark
    string    Domain name remarks.
  configs.origin_request_header.[N].name
    string    Retrieval request header. A header contains 1 to 64 characters, including letters, digits and hyphens (-).
  configs.origin_request_header.[N].value
    string    Value of the retrieval request header. This parameter is optional for the delete operation. A value contains 1 to 512 characters. Variables, for example, $client_ip and $remote_port, are not supported.
  configs.origin_request_header.[N].action
    string    Operation type of the retrieval request header.The value can be delete or set. set: If the header does not exist in the original retrieval request, add the header before setting its value.
  configs.http_response_header.[N].name
    string    HTTP response header. Possible values: Content-Disposition, Content-Language, Access-Control-Allow-Origin, Access-Control-Allow-Methods, Access-Control-Max-Age, Access-Control-Expose-Headers, or custom headers. A header contains 1 to 100 characters, including letters, digits, and hyphens (-), and starts with a letter.
  configs.http_response_header.[N].value
    string    Value of the HTTP response header. A value contains 1 to 256 characters, including letters, digits, and special characters (.-_*#!&+|^~'/":;,=@?<>).
  configs.http_response_header.[N].action
    string    Operation type of the HTTP response header. The value can be set or delete. Some headers can only be set. Some custom headers cannot be deleted or set.
  configs.url_auth.status
    string    Whether to enable token authentication. The options are **on** (enabled) and **off** (disabled).
  configs.url_auth.type
    string    Method for signing URLs.
    **type_a**: method A.
    **type_b**: method B.
    **type_c1**: method C1.
    **type_c2**: method C2.
  configs.url_auth.expire_time
    integer    Expiration time, in seconds.
  configs.url_auth.sign_method
    string    Encryption algorithm.
  configs.url_auth.match_type
    string    Authentication scope.
  configs.url_auth.inherit_config.status
    string    Whether to enable authentication inheritance. The options are **on** (enabled) and **off** (disabled).
  configs.url_auth.inherit_config.inherit_type
    string    Authentication inheritance settings.
    The value can be **m3u8**, **mpd**, or **m3u8,mpd**.
  configs.url_auth.inherit_config.inherit_time_type
    string    Time type of the files that inherits authentication settings.
    **sys_time**: current system time. **parent_url_time**: time when a user accesses the M3U8/MPD file.
  configs.url_auth.key
    string    Signing key.
  configs.url_auth.backup_key
    string    Secondary key.
  configs.url_auth.sign_arg
    string    Authentication parameters.
  configs.url_auth.time_format
    string    Time format.
    **dec**: decimal.
    **hex**: hexadecimal.
  configs.https.https_status
    string    Whether HTTPS is enabled. Possible values: **on** (yes) and **off** (no).
  configs.https.certificate_name
    string    Certificate name.
  configs.https.certificate_value
    string    Content of the certificate used by the HTTPS protocol. The value must be PEM encoded.
  configs.https.expire_time
    integer    Certificate expiration time.
     > The value is in UTC format.
  configs.https.certificate_source
    integer    Certificate source. **1**: Huawei-managed certificate; **0**: your own certificate.
  configs.https.certificate_type
    string    Certificate type. **server**: international; **server_sm**: Chinese SM.
  configs.https.http2_status
    string    Whether HTTP/2 is used. Possible values: **on** (yes) and **off** (no).
  configs.https.tls_version
    string    Transport Layer Security (TLS).
  configs.https.ocsp_stapling_status
    string    Whether Online Certificate Status Protocol (OCSP) stapling is enabled. Possible values: **on** (yes) and **off** (no).
  configs.sources.[N].origin_addr
    string    IP address or domain name of the origin server.
  configs.sources.[N].origin_type
    string    Origin server type.
    - **ipaddr**: origin server IP address.
    - **domain**: origin server domain name.
    - **obs_bucket**: OBS bucket domain name.
    - **third_bucket**: third-party bucket.
  configs.sources.[N].priority
    integer    Origin server priority. Possible values: **70** (primary) and **30** (standby).
  configs.sources.[N].weight
    integer    Weight.ranges from 1 to 100.
  configs.sources.[N].obs_web_hosting_status
    string    Whether static hosting is enabled for an OBS bucket. Possible values: **0** (disabled) and **1** (enabled). This parameter is passed only when **origin_type** is set to **obs_bucket**.
  configs.sources.[N].http_port
    integer    HTTP port. Default value: **80**. The port number ranges from 1 to 65535.
  configs.sources.[N].https_port
    integer    HTTPS port. Default value: **443**. The port number ranges from 1 to 65535.
  configs.sources.[N].host_name
    string    Retrieval host. The default value is the acceleration domain name.
  configs.sources.[N].obs_bucket_type
    string    OBS bucket type.
    - **private**: private bucket.
    - **public**: public bucket. The default value is **public**.
  configs.sources.[N].bucket_access_key
    string    Access key of the third-party bucket.
     > This parameter is mandatory when the origin server is a third-party bucket.
  configs.sources.[N].bucket_secret_key
    string    Secret key of the third-party bucket.
     > This parameter is mandatory when the origin server is a third-party bucket.
  configs.sources.[N].bucket_region
    string    Region of the third-party bucket.
     > This parameter is mandatory when the origin server is a third-party bucket.
  configs.sources.[N].bucket_name
    string    Name of the third-party bucket.
     > This parameter is mandatory when the origin server is a third-party bucket.
  configs.origin_protocol
    string    Content retrieval protocol. Possible values: **follow** (same as user requests), **http** (HTTP, default value), and **https** (HTTPS).
  configs.origin_follow302_status
    string    -
  configs.cache_rules.[N].match_type
    string    Type. **all**: Match all files. **file_extension**: match by file name extension. **catalog**: match by directory. **full_path**: match by full path. **home_page**: match by homepage.
  configs.cache_rules.[N].match_value
    string    Cache content based on the cache rule. If **match_type** is set to **all**, this parameter is left blank. If **match_type** is set to **file_extension**, the value of this parameter is a list of file types. A file type starts with a period (.). File types are separated by commas (,), for example, **.jpg,.zip,.exe**. Up to 20 file types are supported. If **match_type** is set to **catalog**, the value of this parameter is a list of directories. A directory starts with a slash (/). Directories are separated by commas (,), for example, **/test/folder01,/test/folder02**. Up to 20 directories are supported. If **match_type** is set to **full_path**, the value of this parameter is a full path. A full path starts with a slash (/). Wildcard characters (\*) are supported, for example, **/test/index.html,/test/\*.jpg**. When **match_type** is set to **home_page**, this parameter is left blank.
  configs.cache_rules.[N].ttl
    integer    Cache age. The maximum cache age is 365 days.
  configs.cache_rules.[N].ttl_unit
    string    Unit of the cache age. **s**: second; **m**: minute; **h**: hour; **d**: day.
  configs.cache_rules.[N].priority
    integer    Priority of this rule. The default value is **1**. A larger value indicates a higher priority. The value ranges from 1 to 100. The priority of a rule must be unique.
  configs.cache_rules.[N].follow_origin
    string    Origin cache control status. Possible values: **on** (enabled) and **off** (disabled).
  configs.cache_rules.[N].url_parameter_type
    string    URL parameters. **del_params**: Ignore specific URL parameters. **reserve_params**: Retain specific URL parameters. **ignore_url_params**: Ignore all URL parameters. **full_url**: Retain all URL parameters.
  configs.cache_rules.[N].url_parameter_value
    string    URL parameter values, which are separated by commas (,). Up to 10 values can be set.
  configs.ip_filter.type
    string    IP ACL type. **off**: Disable the IP ACL. **black**: IP address blacklist. **white**: IP address whitelist.
  configs.ip_filter.value
    string    IP address blacklist or whitelist. This parameter is optional when **type** is set to **off**. A list contains up to 150 IP addresses and subnets, which are separated by commas (,). IPv6 addresses are supported. Duplicate IP addresses and IP address segments will be removed. Addresses with wildcard characters are not supported, for example, 192.168.0.*.
  configs.referer.type
    string    Referer validation type. **off**: Disable referer validation. **black**: referer blacklist. **white**: referer whitelist.
  configs.referer.value
    string    Domain names or IP addresses, which are separated by commas (,). Wildcard domain names and domain names with port numbers are supported. Enter up to 400 domain names and IP addresses. The port number ranges from 1 to 65535.
  configs.referer.include_empty
    boolean    Whether a blank referer is included. A referer blacklist including blank referers indicates that requests without any referers are not allowed to access. A referer whitelist including blank referers indicates that requests without any referers are allowed to access. Default value: **false**.
  configs.force_redirect.status
    string    Whether to enable force redirect. Possible values: **on** (enabled) and **off** (disabled).
  configs.force_redirect.type
    string    Force redirect type. Possible values: **http** (force redirect to HTTP) and **https** (force redirect to HTTPS).
  configs.force_redirect.redirect_code
    integer    Redirect status code 301 or 302.
  configs.compress.status
    string    Whether smart compression is enabled. (**on**: enabled; **off**: disabled).
  configs.compress.type
    string    Smart compression type. (**gzip**: gzip; **br**: Brotli).
  configs.compress.file_type
    string    Formats of files to compress. Enter up to 200 characters.
    Use commas (,) to separate formats. Each format contains up to 50 characters.
    The default value is **.js,.html,.css,.xml,.json,.shtml,.htm** when smart compression is used for the first time. When this function is used again and this value is left empty, the result of the previous setting is used.
  configs.cache_url_parameter_filter.type
    string    Operation type of caching URL parameter.
    **full_url**: All parameters are cached. **ignore_url_params**: All parameters are ignored. **del_params**: Specific URL parameters are ignored. **reserve_params**: Specific URL parameters are retained.
    >   The following parameters of this API are adjusted:
    >   - Replaced **del_args** with **del_params**.
    >   - Replaced **reserve_args** with **reserve_params**.
  configs.cache_url_parameter_filter.value
    string    Separate with semicolons when multiple params
  configs.ipv6_accelerate
    integer    IPv6 settings (**1**: enabled; **0**: disabled).
  configs.error_code_cache.[N].code
    integer    Error codes 400, 403, 404, 405, 414, 500, 501, 502, 503, and 504 are available.
  configs.error_code_cache.[N].ttl
    integer    Error code cache age, in seconds. The value ranges from 0 to 31,536,000 (365 days each year by default).
  configs.origin_range_status
    string    Range-based retrieval, that is, segment-based content retrieval.
    To enable Range-based retrieval, the origin server must support Range requests, that is, requests with the Range field in the headers. Otherwise, content retrieval may fail.
    **on**: Enable it.
    **off**: Disable it.
  configs.user_agent_filter.type
    string    User-Agent blacklist or whitelist type.
    **off**: The User-Agent blacklist and whitelist is disabled.
    **black**: User-Agent blacklist.
    **white**: User-Agent whitelist.
  configs.user_agent_filter.value
    string    User-Agent blacklist or whitelist. This parameter is optional when **type** is set to **off**. Up to 10 rules can be configured. A single rule contains up to 100 characters. Rules are separated by comma (,).
  configs.user_agent_filter.ua_list.[N]
    array<string>    User-Agent blacklist or whitelist. This parameter is optional when **type** is set to **off**. Up to 10 rules can be configured. A rule contains up to 100 characters. When **ua_list** and **value** are both set, **ua_list** is used.
  configs.origin_request_url_rewrite.[N].priority
    integer    Priority of a URL rewrite rule.
    The priority of a rule is mandatory and must be unique.
    The rule with the highest priority will be used for matching first.
    The priority is an integer ranging from 1 to 100. A greater number indicates a higher priority.
  configs.origin_request_url_rewrite.[N].match_type
    string    Match type.
    **all**: all files.
    **file_path**: URL path.
    **wildcard**
  configs.origin_request_url_rewrite.[N].source_url
    string    URL to be rewritten.
    A URL starts with a slash (/) and does not contain http://, https://, or the domain name.
    A URL contains up to 512 characters.
    Wildcards (\*) are supported, for example, /test/\*/\*.mp4.
    When Match Mode is Path, query strings in the original URL will be removed after rewrite.
  configs.origin_request_url_rewrite.[N].target_url
    string    URL after rewrite.
    A URL starts with a slash (/) and does not contain http://, https://, or the domain name.
    A URL contains up to 256 characters.
    The nth wildcard (*) field can be substituted with $n, where n = 1, 2, 3..., for example, /newtest/$1/$2.jpg.
  configs.flexible_origin.[N].match_type
    string    URI match mode. The value can be **file_extension** or **file_path**.
  configs.flexible_origin.[N].match_pattern
    string    **file_extension**:
    All file types are supported.
    A file type starts with a period (.). File types are separated by semicolons (;).
    Up to 20 file types are supported.
    **file_path**: A path starts with a slash (/). Paths are separated by semicolons (;). Up to 20 paths are supported.
  configs.flexible_origin.[N].priority
    integer    The priority value ranges from 1 to 100. The larger the value, the higher the priority.
  configs.flexible_origin.[N].back_sources.[N].sources_type
    string    Origin server type.
    Possible values: **ipaddr** (IP address), **domain** (domain name), and **obs_bucket** (OBS bucket).
  configs.flexible_origin.[N].back_sources.[N].ip_or_domain
    string    IP address or domain name of the origin server.
  configs.flexible_origin.[N].back_sources.[N].obs_bucket_type
    string    OBS bucket type.
    - **private**: private bucket.
    - **public**: public bucket.
  configs.flexible_origin.[N].back_sources.[N].http_port
    integer    HTTP port, ranging from 1 to 65535.
  configs.flexible_origin.[N].back_sources.[N].https_port
    integer    HTTPS port, ranging from 1 to 65535.
  configs.slice_etag_status
    string    Whether ETag is verified during origin pull. Possible values: **on** (yes) and **off** (no).
  configs.origin_receive_timeout
    integer    Retrieval timeout interval, in seconds.
  configs.remote_auth.remote_authentication
    string    Whether remote authentication is enabled. The options are **on** (enabled) and **off** (disabled).
  configs.remote_auth.remote_auth_rules.auth_server
    string    Address of a reachable server.
    The URL must include http:// or https://. The address cannot be a local address such as localhost or 127.0.0.1.
    The address cannot be an acceleration domain name added on CDN.
  configs.remote_auth.remote_auth_rules.request_method
    string    Request method supported by the authentication server. GET, POST, and HEAD are supported.
  configs.remote_auth.remote_auth_rules.file_type_setting
    string    **all**: Requests for all files are authenticated.
    **specific_file**: Requests for files of specific types are authenticated. Example: **jpg|MP4**
    File types are case insensitive. For example, **jpg** and **JPG** indicate the same file type. File types are separated by vertical bars (|).
  configs.remote_auth.remote_auth_rules.specified_file_type
    string    The value contains up to 512 characters. This parameter is mandatory when **file_type_setting** is set to **specific_file**. In other cases, this parameter is left blank.
    The value contains letters and digits. File types are separated by vertical bars (|), for example, **jpg|mp4**. This field is verified only when it is mandatory.
  configs.remote_auth.remote_auth_rules.reserve_args_setting
    string    Parameters that need to be authenticated in user requests. The options are **reserve_all_args** (retain all URL parameters), **reserve_specific_args** (retain specified URL parameters), and **ignore_all_args** (ignore all URL parameters).
  configs.remote_auth.remote_auth_rules.reserve_args
    string    This parameter is mandatory when **reserve_args_setting** is set to **reserve_specific_args**. In other cases, this parameter is left blank. Parameters are separated by vertical bars (|), for example, **key1|key2**.
  configs.remote_auth.remote_auth_rules.add_custom_args_rules.[N].type
    string    Type. The options are **custom_var** (custom) and **nginx_preset_var** (preset). Set this parameter to **custom_var**.
  configs.remote_auth.remote_auth_rules.add_custom_args_rules.[N].key
    string    Parameter.
  configs.remote_auth.remote_auth_rules.add_custom_args_rules.[N].value
    string    Value.
  configs.remote_auth.remote_auth_rules.reserve_headers_setting
    string    Headers to be authenticated in user requests. The options are **reserve_all_headers** (retain all request headers), **reserve_specific_headers** (retain specified request headers), and **ignore_all_headers** (ignore all request headers).
  configs.remote_auth.remote_auth_rules.add_custom_headers_rules.[N].type
    string    Type. The options are **custom_var** (custom) and **nginx_preset_var** (preset). Set this parameter to **custom_var**.
  configs.remote_auth.remote_auth_rules.add_custom_headers_rules.[N].key
    string    Parameter.
  configs.remote_auth.remote_auth_rules.add_custom_headers_rules.[N].value
    string    Value.
  configs.remote_auth.remote_auth_rules.auth_success_status
    string    Status code returned by the remote authentication server to CDN nodes when authentication is successful. Value range: 2*xx* and 3*xx*.
  configs.remote_auth.remote_auth_rules.auth_failed_status
    string    Status code returned by the remote authentication server to CDN nodes when authentication fails. Value range: 4*xx* and 5*xx*.
  configs.remote_auth.remote_auth_rules.response_status
    string    Status code returned by CDN nodes to users when authentication fails. Value range: 2*xx*, 3*xx*, 4*xx*, and 5*xx*.
  configs.remote_auth.remote_auth_rules.timeout
    integer    Duration from the time when a CDN node forwards an authentication request to the time when the CDN node receives the result returned by the remote authentication server. Enter **0** or a value ranging from 50 to 3000. The unit is millisecond.
  configs.remote_auth.remote_auth_rules.timeout_action
    string    How CDN nodes process a user request after authentication times out.
    **pass**: The user request is allowed and the corresponding resource is returned after the authentication times out.
    **forbid**: The user request is rejected after the authentication times out and the configured status code is returned to the user.
  configs.remote_auth.remote_auth_rules.reserve_headers
    string    This parameter is mandatory when **reserve_headers_setting** is set to **reserve_specific_headers**. In other cases, this parameter is left blank. Request headers are separated by vertical bars (|), for example, **key1|key2**.
  configs.websocket.status
    string    Status.
    **on**: enabled; **off**: disabled.
  configs.websocket.timeout
    integer    Timeout interval for responses from the origin server. The value ranges from 1 to 300, in seconds.
  configs.video_seek.enable_video_seek
    boolean    Video seek status.
    **true**: enabled; **false**: disabled.
     > When this parameter is set to **false**, the API for querying domain name configuration does not return the video seek setting information.
  configs.video_seek.enable_flv_by_time_seek
    boolean    Time-based FLV seek status.
    **true**: enabled; **false**: disabled.
  configs.video_seek.start_parameter
    string    URL parameter indicating the start position of the offset. The value contains up to 64 characters.
  configs.video_seek.end_parameter
    string    URL parameter indicating the start position of the offset. The value contains up to 64 characters.
  configs.request_limit_rules.[N].status
    string    The value of **status** can only be **on**. **off** is invalid.
     > If **request_limit_rules** is left empty, request rate limiting is disabled.
     > This parameter is used in earlier APIs and will be deprecated.
  configs.request_limit_rules.[N].priority
    integer    Priority. A larger value indicates a higher priority. The value ranges from 1 to 100.
  configs.request_limit_rules.[N].match_type
    string    Match type. The options are **all** (all files) and **catalog** (directory).
  configs.request_limit_rules.[N].match_value
    string    Match type value.
    When **match_type** is set to **all**, leave this parameter empty.
    When **match_type** is set to **catalog**, the value is a directory address starting with a slash (/), for example, **/test**.
     > This parameter is mandatory when **match_type** is set to **catalog**.
  configs.request_limit_rules.[N].type
    string    Rate limit mode. Currently, only rate limit by traffic is supported. This parameter can only be set to **size**.
  configs.request_limit_rules.[N].limit_rate_after
    integer    Rate limiting condition. **type=size,limit_rate_after=50** indicates that the speed is limited to the value of **limit_rate_after** after 50 bytes are transmitted.
    Unit: Bps (bytes per second). Value range: 0 to 1,073,741,824.
  configs.request_limit_rules.[N].limit_rate_value
    integer    Rate limit, in Bps. The value ranges from 0 to 104,857,600.
  configs.ip_frequency_limit.status
    string    Status. The options are **on** (enabled) and **off** (disabled).
  configs.ip_frequency_limit.qps
    integer    Access threshold, in times/second.
  configs.hsts.status
    string    Status. The options are **on** (enabled) and **off** (disabled).
  configs.hsts.max_age
    integer    Expiration time, that is, the TTL of the response header **Strict-Transport-Security** on the client. Unit: second.
  configs.hsts.include_subdomains
    string    Whether subdomain names are included. The options are **on** (included) and **off** (not included).
  configs.quic.status
    string    Status. The options are **on** (enabled) and **off** (disabled).
  configs.error_code_redirect_rules.[N].error_code
    integer    Redirection error code. Currently, the following status codes are supported:
    4xx: 400, 403, 404, 405, 414, 416, 451
    5xx: 500, 501, 502, 503, 504
  configs.error_code_redirect_rules.[N].target_code
    integer    Redirection status code. The value can be **301** or **302**.
  configs.error_code_redirect_rules.[N].target_link
    string    Destination URL for redirection.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configs": {
    "compress": {
      "force_redirect": {
        "status": "on",
        "type": "http"
      },
      "origin_protocol": "follow",
      "sources": [
        {
          "http_port": 80,
          "https_port": 443,
          "origin_addr": "192.168.1.1",
          "origin_type": "ipaddr",
          "priority": 70,
          "weight": 50
        }
      ],
      "status": "off"
    },
    "http_response_header": [],
    "https": {
      "https_status": "off"
    },
    "origin_request_header": [],
    "url_auth": {
      "status": "off"
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
