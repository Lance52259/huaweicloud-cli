# UpdateDomainFullConfig

This API is used to modify the domain name configuration.
You can modify the retrieval request header, HTTP header, URL validation, certificate, origin server, origin protocol, redirect retrieval, IPv6, smart compression, status code cache age, range-based retrieval, User-Agent access control list (ACL), retrieval request URL rewriting, custom error page, cache rule, IP address ACL, referer validation, force redirect .

- Service: CDN (CDN)
- API Version: v1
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
  --configs.cache_rules.[N].follow_origin
    optional    string    body    Origin cache control status. Possible values: **on** (enabled) and **off** (disabled).
  --configs.cache_rules.[N].match_type
    optional    string    body    Type. **all**: Match all files. **file_extension**: match by file name extension. **catalog**: match by directory. **full_path**: match by full path. **home_page**: match by homepage.
  --configs.cache_rules.[N].match_value
    optional    string    body    Cache content based on the cache rule. If **match_type** is set to **all**, this parameter is left blank. If **match_type** is set to **file_extension**, the value of this parameter is a list of file types. A file type starts with a period (.). File types are separated by commas (,), for example, **.jpg,.zip,.exe**. Up to 20 file types are supported. If **match_type** is set to **catalog**, the value of this parameter is a list of directories. A directory starts with a slash (/). Directories are separated by commas (,), for example, **/test/folder01,/test/folder02**. Up to 20 directories are supported. If **match_type** is set to **full_path**, the value of this parameter is a full path. A full path starts with a slash (/). Wildcard characters (\*) are supported, for example, **/test/index.html,/test/\*.jpg**. When **match_type** is set to **home_page**, this parameter is left blank.
  --configs.cache_rules.[N].priority
    optional    integer    body    Priority of this rule. The default value is **1**. A larger value indicates a higher priority. The value ranges from 1 to 100. The priority of a rule must be unique.
  --configs.cache_rules.[N].ttl
    optional    integer    body    Cache age. The maximum cache age is 365 days.
  --configs.cache_rules.[N].ttl_unit
    optional    string    body    Unit of the cache age. **s**: second; **m**: minute; **h**: hour; **d**: day.
  --configs.cache_rules.[N].url_parameter_type
    optional    string    body    URL parameters. **del_params**: Ignore specific URL parameters. **reserve_params**: Retain specific URL parameters. **ignore_url_params**: Ignore all URL parameters. **full_url**: Retain all URL parameters.
  --configs.cache_rules.[N].url_parameter_value
    optional    string    body    URL parameter values, which are separated by commas (,). Up to 10 values can be set.
  --configs.cache_url_parameter_filter.type
    optional    string    body    Operation type of caching URL parameter.
    **full_url**: All parameters are cached. **ignore_url_params**: All parameters are ignored. **del_params**: Specific URL parameters are ignored. **reserve_params**: Specific URL parameters are retained.
    >   The following parameters of this API are adjusted:
    >   - Replaced **del_args** with **del_params**.
    >   - Replaced **reserve_args** with **reserve_params**.
  --configs.cache_url_parameter_filter.value
    optional    string    body    Separate with semicolons when multiple params
  --configs.compress.file_type
    optional    string    body    Formats of files to compress. Enter up to 200 characters.
    Use commas (,) to separate formats. Each format contains up to 50 characters.
    The default value is **.js,.html,.css,.xml,.json,.shtml,.htm** when smart compression is used for the first time. When this function is used again and this value is left empty, the result of the previous setting is used.
  --configs.compress.status
    optional    string    body    Whether smart compression is enabled. (**on**: enabled; **off**: disabled).
  --configs.compress.type
    optional    string    body    Smart compression type. (**gzip**: gzip; **br**: Brotli).
  --configs.error_code_cache.[N].code
    optional    integer    body    Error codes 400, 403, 404, 405, 414, 500, 501, 502, 503, and 504 are available.
  --configs.error_code_cache.[N].ttl
    optional    integer    body    Error code cache age, in seconds. The value ranges from 0 to 31,536,000 (365 days each year by default).
  --configs.error_code_redirect_rules.[N].error_code
    optional    integer    body    Redirection error code. Currently, the following status codes are supported:
    4xx: 400, 403, 404, 405, 414, 416, 451
    5xx: 500, 501, 502, 503, 504
  --configs.error_code_redirect_rules.[N].target_code
    optional    integer    body    Redirection status code. The value can be **301** or **302**.
  --configs.error_code_redirect_rules.[N].target_link
    optional    string    body    Destination URL for redirection.
  --configs.force_redirect.redirect_code
    optional    integer    body    Redirect status code 301 or 302.
  --configs.force_redirect.status
    optional    string    body    Whether to enable force redirect. Possible values: **on** (enabled) and **off** (disabled).
  --configs.force_redirect.type
    optional    string    body    Force redirect type. Possible values: **http** (force redirect to HTTP) and **https** (force redirect to HTTPS).
  --configs.http_response_header.[N].action
    optional    string    body    Operation type of the HTTP response header. The value can be set or delete. Some headers can only be set. Some custom headers cannot be deleted or set.
  --configs.http_response_header.[N].name
    optional    string    body    HTTP response header. Possible values: Content-Disposition, Content-Language, Access-Control-Allow-Origin, Access-Control-Allow-Methods, Access-Control-Max-Age, Access-Control-Expose-Headers, or custom headers. A header contains 1 to 100 characters, including letters, digits, and hyphens (-), and starts with a letter.
  --configs.http_response_header.[N].value
    optional    string    body    Value of the HTTP response header. A value contains 1 to 256 characters, including letters, digits, and special characters (.-_*#!&+|^~'/":;,=@?<>).
  --configs.https.certificate_name
    optional    string    body    tains 3 to 64 characters. This parameter is mandatory when a certificate is configured.
  --configs.https.certificate_source
    optional    integer    body    Certificate type. **0**: your own certificate. This parameter is mandatory when a certificate is configured.
  --configs.https.certificate_value
    optional    string    body    Content of the certificate used by the HTTPS protocol. This parameter is mandatory when a certificate is configured. The value is in PEM format.
  --configs.https.http2_status
    optional    string    body    Whether HTTP/2 is used. **on**: yes; **off**: no. Default value: **off**. When **https_status** is set to **off**, this parameter does not take effect.
  --configs.https.https_status
    optional    string    body    Whether to enable HTTPS. **on**: enabled; **off**: disabled.
  --configs.https.private_key
    optional    string    body    Private key used by the HTTPS protocol. This parameter is mandatory when a certificate is configured. The value is in PEM format.
  --configs.https.tls_version
    optional    string    body    Transport Layer Security (TLS). Currently, **TLSv1.0**, **TLSv1.1**, **TLSv1.2**, and **TLSv1.3** are supported. By default, all versions are enabled. You can enable a single version or consecutive versions. To enable multiple versions, use commas (,) to separate versions, for example, **TLSv1.1,TLSv1.2**.
  --configs.ip_filter.type
    optional    string    body    IP ACL type. **off**: Disable the IP ACL. **black**: IP address blacklist. **white**: IP address whitelist.
  --configs.ip_filter.value
    optional    string    body    IP address blacklist or whitelist. This parameter is optional when **type** is set to **off**. A list contains up to 150 IP addresses and subnets, which are separated by commas (,). IPv6 addresses are supported. Duplicate IP addresses and IP address segments will be removed. Addresses with wildcard characters are not supported, for example, 192.168.0.*.
  --configs.ipv6_accelerate
    optional    integer    body    IPv6 settings (**1**: enabled; **0**: disabled).
  --configs.origin_follow302_status
    optional    string    body    Redirect retrieval (**on**: enabled; **off**: disabled).
  --configs.origin_protocol
    optional    string    body    Content retrieval protocol. Possible values: **follow** (same as user requests), **http** (HTTP, default value), and **https** (HTTPS).
  --configs.origin_range_status
    optional    string    body    Range-based retrieval, that is, segment-based content retrieval.
    To enable Range-based retrieval, the origin server must support Range requests, that is, requests with the Range field in the headers. Otherwise, content retrieval may fail.
    **on**: Enable it.
    **off**: Disable it.
  --configs.origin_request_header.[N].action
    optional    string    body    Operation type of the retrieval request header.The value can be delete or set. set: If the header does not exist in the original retrieval request, add the header before setting its value.
  --configs.origin_request_header.[N].name
    optional    string    body    Retrieval request header. A header contains 1 to 64 characters, including letters, digits and hyphens (-).
  --configs.origin_request_header.[N].value
    optional    string    body    Value of the retrieval request header. This parameter is optional for the delete operation. A value contains 1 to 512 characters. Variables, for example, $client_ip and $remote_port, are not supported.
  --configs.origin_request_url_rewrite.[N].match_type
    optional    string    body    Match type.
    **all**: all files.
    **file_path**: URL path.
    **wildcard**
  --configs.origin_request_url_rewrite.[N].priority
    optional    integer    body    Priority of a URL rewrite rule.
    The priority of a rule is mandatory and must be unique.
    The rule with the highest priority will be used for matching first.
    The priority is an integer ranging from 1 to 100. A greater number indicates a higher priority.
  --configs.origin_request_url_rewrite.[N].source_url
    optional    string    body    URL to be rewritten.
    A URL starts with a slash (/) and does not contain http://, https://, or the domain name.
    A URL contains up to 512 characters.
    Wildcards (\*) are supported, for example, /test/\*/\*.mp4.
    When Match Mode is Path, query strings in the original URL will be removed after rewrite.
  --configs.origin_request_url_rewrite.[N].target_url
    optional    string    body    URL after rewrite.
    A URL starts with a slash (/) and does not contain http://, https://, or the domain name.
    A URL contains up to 256 characters.
    The nth wildcard (*) field can be substituted with $n, where n = 1, 2, 3..., for example, /newtest/$1/$2.jpg.
  --configs.referer.include_empty
    optional    boolean    body    Whether a blank referer is included. A referer blacklist including blank referers indicates that requests without any referers are not allowed to access. A referer whitelist including blank referers indicates that requests without any referers are allowed to access. Default value: **false**.
  --configs.referer.type
    optional    string    body    Referer validation type. **off**: Disable referer validation. **black**: referer blacklist. **white**: referer whitelist.
  --configs.referer.value
    optional    string    body    Domain names or IP addresses, which are separated by commas (,). Wildcard domain names and domain names with port numbers are supported. Enter up to 400 domain names and IP addresses. The port number ranges from 1 to 65535.
  --configs.sources.[N].bucket_access_key
    optional    string    body    Access key of the third-party bucket.
     > This parameter is mandatory when the origin server is a third-party bucket.
  --configs.sources.[N].bucket_name
    optional    string    body    Name of the third-party bucket.
     > This parameter is mandatory when the origin server is a third-party bucket.
  --configs.sources.[N].bucket_region
    optional    string    body    Region of the third-party bucket.
     > This parameter is mandatory when the origin server is a third-party bucket.
  --configs.sources.[N].bucket_secret_key
    optional    string    body    Secret key of the third-party bucket.
     > This parameter is mandatory when the origin server is a third-party bucket.
  --configs.sources.[N].host_name
    optional    string    body    Retrieval host. The default value is the acceleration domain name.
  --configs.sources.[N].http_port
    optional    integer    body    HTTP port. Default value: **80**. The port number ranges from 1 to 65535.
  --configs.sources.[N].https_port
    optional    integer    body    HTTPS port. Default value: **443**. The port number ranges from 1 to 65535.
  --configs.sources.[N].obs_bucket_type
    optional    string    body    OBS bucket type.
    - **private**: private bucket.
    - **public**: public bucket. The default value is **public**.
  --configs.sources.[N].obs_web_hosting_status
    optional    string    body    Whether static hosting is enabled for an OBS bucket. Possible values: **0** (disabled) and **1** (enabled). This parameter is passed only when **origin_type** is set to **obs_bucket**.
  --configs.sources.[N].origin_addr
    optional    string    body    IP address or domain name of the origin server.
  --configs.sources.[N].origin_type
    optional    string    body    Origin server type.
    - **ipaddr**: origin server IP address.
    - **domain**: origin server domain name.
    - **obs_bucket**: OBS bucket domain name.
    - **third_bucket**: third-party bucket.
  --configs.sources.[N].priority
    optional    integer    body    Origin server priority. Possible values: **70** (primary) and **30** (standby).
  --configs.sources.[N].weight
    optional    integer    body    Weight.ranges from 1 to 100.
  --configs.url_auth.expire_time
    optional    integer    body    Expiration time. The value ranges from 0 to 31536000, in seconds.
  --configs.url_auth.key
    optional    string    body    An authentication key contains 6 to 32 characters, including letters and digits.
  --configs.url_auth.status
    optional    string    body    Status of A/B/C URL signing method. The value can be off or on.
  --configs.url_auth.time_format
    optional    string    body    Time format.
    dec:Decimal
    hex:Hexadecimal
    Method A:Only the decimal format is supported.
    Method B:Only the decimal format is supported.
    Method C1:Only the hexadecimal format is supported.
    Method C2:The decimal and hexadecimal formats are supported.
  --configs.url_auth.type
    optional    string    body    Signing Method
    type_a:Method A
    type_b:Method B
    type_c1:Method C1
    type_c2:Method C2
  --configs.user_agent_filter.type
    optional    string    body    User-Agent blacklist or whitelist type.
    **off**: The User-Agent blacklist and whitelist is disabled.
    **black**: User-Agent blacklist.
    **white**: User-Agent whitelist.
  --configs.user_agent_filter.ua_list.[N]
    optional    array<string>    body    User-Agent blacklist or whitelist. This parameter is optional when **type** is set to **off**. Up to 10 rules can be configured. A rule contains up to 100 characters. When **ua_list** and **value** are both set, **ua_list** is used.
  --configs.user_agent_filter.value
    optional    string    body    User-Agent blacklist or whitelist. This parameter is optional when **type** is set to **off**. Up to 10 rules can be configured. A single rule contains up to 100 characters. Rules are separated by comma (,).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN UpdateDomainFullConfig/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN UpdateDomainFullConfig/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "configs": {
      "cache_rules": [
        {
          "follow_origin": "string",
          "match_type": "string",
          "match_value": "string",
          "priority": 0,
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
      "compress": {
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
          "target_code": 301,
          "target_link": "https://www.example.com/error.html"
        }
      ],
      "force_redirect": {
        "redirect_code": 0,
        "status": "string",
        "type": "string"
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
        "certificate_value": "string",
        "http2_status": "string",
        "https_status": "string",
        "private_key": "string",
        "tls_version": "string"
      },
      "ip_filter": {
        "type": "string",
        "value": "string"
      },
      "ipv6_accelerate": 0,
      "origin_follow302_status": "string",
      "origin_protocol": "string",
      "origin_range_status": "string",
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
      "referer": {
        "include_empty": true,
        "type": "string",
        "value": "string"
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
          "weight": 70
        }
      ],
      "url_auth": {
        "expire_time": 0,
        "key": "string",
        "status": "string",
        "time_format": "string",
        "type": "string"
      },
      "user_agent_filter": {
        "type": "string",
        "ua_list": [
          {}
        ],
        "value": "string"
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
hcloud CDN UpdateDomainFullConfig/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
