# ListRuleDetails

This API is used to list rules in the rules engine.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/configuration/domains/{{domain_name}}/rules`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_name
    required    string    path    **Definition**
    Acceleration domain name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CDN ListRuleDetails/v2 --cli-profile=profileName --domain_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  rules.[N].rule_id
    string    **Definition**
    Rule ID.
    **Constraints**
    N/A
    **Range**
    N/A
  rules.[N].name
    string    **Definition**
    Rule name.
    **Constraints**
    N/A
    **Range**
    N/A
  rules.[N].status
    string    Rule status. The value can be on (enabled) or off (disabled).
  rules.[N].priority
    integer    **Definition**
    Rule priority. A larger value indicates a higher priority.
    **Constraints**
    N/A
    **Range**
    1 to 1000
  rules.[N].conditions.match.logic
    string    **Definition**
    Logical operator.
    **Constraints**
    N/A
    **Range**
    - and: AND relationship.
    - or: OR relationship.
    
    **Default Value**
    N/A
  rules.[N].conditions.match.criteria.[N].match_target_type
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
  rules.[N].conditions.match.criteria.[N].match_target_name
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
  rules.[N].conditions.match.criteria.[N].match_type
    string    **Definition**
    Match algorithm.
    **Constraints**
    N/A
    **Range**
    contains：Any condition specified in match_pattern is matched.
    **Default Value**
    N/A
  rules.[N].conditions.match.criteria.[N].match_pattern.[N]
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
  rules.[N].conditions.match.criteria.[N].negate
    boolean    **Definition**
    Whether to perform negation. This parameter is used together with match_type. For example, if negate is set to true and match_type is set to contains, the actual service logic is converted to not_contains.
    **Constraints**
    N/A
    **Range**
    - true: negated.
    - false: not negated.
    
    **Default Value**
    false
  rules.[N].conditions.match.criteria.[N].case_sensitive
    boolean    **Definition**
    Case insensitive or not.
    **Constraints**
    N/A
    **Range**
    - true: case sensitive.
    - false: case-insensitive.
    
    **Default Value**
    false
  rules.[N].conditions.match.criteria.[N].logic
    string    **Definition**
    Nested condition logic operator.
    **Constraints**
    N/A
    **Range**
    - and: AND relationship.
    - or: OR relationship.
    
    **Default Value**
    N/A
  rules.[N].actions.[N].flexible_origin.[N].sources_type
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
  rules.[N].actions.[N].flexible_origin.[N].ip_or_domain
    string    **Definition**
    IP address or domain name of the origin server.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  rules.[N].actions.[N].flexible_origin.[N].obs_bucket_type
    string    **Definition**
    OBS bucket type.
    **Constraints**
    Mandatory when the origin server is an OBS bucket.
    **Range**
    - private: private bucket.
    - public: public bucket.
    
    **Default Value**
    public
  rules.[N].actions.[N].flexible_origin.[N].bucket_access_key
    string    **Definition**
    Access key of the third-party bucket.
    **Constraints**
    Mandatory when the origin server is a third-party bucket.
    **Range**
    N/A
    **Default Value**
    N/A
  rules.[N].actions.[N].flexible_origin.[N].bucket_secret_key
    string    **Definition**
    Secret key of the third-party bucket.
    **Constraints**
    Mandatory when the origin server is a third-party bucket.
    **Range**
    N/A
    **Default Value**
    N/A
  rules.[N].actions.[N].flexible_origin.[N].bucket_region
    string    **Definition**
    Region of the third-party bucket.
    **Constraints**
    Mandatory when the origin server is a third-party bucket.
    **Range**
    N/A
    **Default Value**
    N/A
  rules.[N].actions.[N].flexible_origin.[N].bucket_name
    string    **Definition**
    Name of the third-party bucket.
    **Constraints**
    Mandatory when the origin server is a third-party bucket.
    **Range**
    N/A
    **Default Value**
    N/A
  rules.[N].actions.[N].flexible_origin.[N].host_name
    string    **Definition**
    Host header.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    Acceleration domain name.
  rules.[N].actions.[N].flexible_origin.[N].origin_protocol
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
  rules.[N].actions.[N].flexible_origin.[N].http_port
    integer    **Definition**
    HTTP port.
    **Constraints**
    N/A
    **Range**
    1 to 65,535.
    **Default Value**
    80
  rules.[N].actions.[N].flexible_origin.[N].https_port
    integer    **Definition**
    HTTPS port.
    **Constraints**
    N/A
    **Range**
    1 to 65,535.
    **Default Value**
    443
  rules.[N].actions.[N].flexible_origin.[N].priority
    integer    **Definition**
    Priority. A larger value indicates a higher priority.
    **Constraints**
    N/A
    **Range**
    1 to 100.
    **Default Value**
    N/A
  rules.[N].actions.[N].flexible_origin.[N].weight
    integer    **Definition**
    Weight. A larger value indicates that content is pulled from this origin server more frequently. If there are multiple origin servers with the same priority, the weight determines the proportion of content pulled from each origin server.
    **Constraints**
    N/A
    **Range**
    1 to 100.
    **Default Value**
    N/A
  rules.[N].actions.[N].origin_request_header.[N].name
    string    Name of a retrieval request header. It contains 1 to 64 characters, including letters, digits, and hyphens (-).
  rules.[N].actions.[N].origin_request_header.[N].value
    string    Value of the retrieval request header. This parameter is optional for the delete operation. The value contains 1 to 512 characters. Variables, for example, *$client_ip* and *$remote_port*, are not supported.
  rules.[N].actions.[N].origin_request_header.[N].action
    string    Operation type of the retrieval request header. Possible values: **delete** and **set**. A request header field can only be deleted or set. **set**: If the header does not exist in the original retrieval request, add the header before setting its value.
  rules.[N].actions.[N].http_response_header.[N].name
    string    HTTP response header. Possible values: **Content-Disposition**, **Content-Language**, **Access-Control-Allow-Origin**, **Access-Control-Allow-Methods**, **Access-Control-Max-Age**, **Access-Control-Expose-Headers**, or custom headers. A header contains 1 to 100 characters, including letters, digits, and hyphens (-), and starts with a letter.
  rules.[N].actions.[N].http_response_header.[N].value
    string    Value of the HTTP response header. A value contains 1 to 256 characters, including letters, digits, and special characters (.-_*#!%&+|^~'"/:;,=@?).
  rules.[N].actions.[N].http_response_header.[N].action
    string    Operation type of the HTTP response header. The value can be **set** or **delete**.
  rules.[N].actions.[N].access_control.type
    string    **Definition**
    Access control type.
    **Constraints**
    N/A
    **Range**
    - block: Block.
    - trust: Allow.
    
    **Default Value**
    N/A
  rules.[N].actions.[N].request_limit_rule.limit_rate_after
    integer    **Definition**
    Rate limit condition.
    > For example, type=size,limit_rate_after=50 indicates that the speed is limited to the value of limit_rate_value after 50 bytes are transmitted.
    
    **Constraints**
    N/A
    **Range**
    0 to 1,073,741,824, in bytes.
    **Default Value**
    N/A
  rules.[N].actions.[N].request_limit_rule.limit_rate_value
    integer    **Definition**
    Rate limit, that is, the maximum access speed after the rate limit is reached.
    **Constraints**
    N/A
    **Range**
    0 to 104,857,600, in bit/s.
    **Default Value**
    N/A
  rules.[N].actions.[N].origin_request_url_rewrite.rewrite_type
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
  rules.[N].actions.[N].origin_request_url_rewrite.source_url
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
  rules.[N].actions.[N].origin_request_url_rewrite.target_url
    string    **Definition**
    URI after rewrite.
    **Constraints**
    **Range**
    - Enter 1 to 256 characters.
    - A URI starts with a slash (/) and does not contain http://, https://, or the domain name.
    
    > The nth wildcard (*) field can be captured by $n, where n = 1, 2, 3, .... Example: /newtest/$1/$2.jpg.
    
    **Default Value**
    N/A
  rules.[N].actions.[N].cache_rule.ttl
    integer    **Definition**
    TTL of a resource cached on CDN PoPs.
    **Constraints**
    Up to 365 days.
    **Range**
    N/A
    **Default Value**
    N/A
  rules.[N].actions.[N].cache_rule.ttl_unit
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
  rules.[N].actions.[N].cache_rule.follow_origin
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
  rules.[N].actions.[N].cache_rule.force_cache
    string    **Definition**
    Forcible cache. Specify whether CDN PoP cache ignores the no-cache, private, and no-store fields in the Cache-Control response header sent from the origin server.
    **Constraints**
    Forcible cache is used together with cache TTL source. For details about the restrictions and configuration effect, see section "PoP Cache Rules" in the User Guide of CDN.
    **Range**
    - on: enabled.
    - off: disabled.
    
    **Default Value**
    off
  rules.[N].actions.[N].request_url_rewrite.rewrite_type
    string    **Definition**
    Rewrite method.
    **Constraints**
    - The **regex** option is a controlled feature and is available only to whitelisted users.
    
    **Range**
    - **simple**: exact
    - **regex**: regular expression
    
    **Default Value**
    **simple**: exact
  rules.[N].actions.[N].request_url_rewrite.source_url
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
  rules.[N].actions.[N].request_url_rewrite.redirect_status_code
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
  rules.[N].actions.[N].request_url_rewrite.redirect_url
    string    **Definition**
    Redirection URL.
    **Constraints**
    - A target URL starts with a slash (/) and does not contain **http://**, **https://**, or the domain name. Example: **/test/index.html**.
    - When the match type is set to full path, the wildcard (\*) can be captured by **$1**. For example, if the content is **/test/\*.jpg** and the redirection URL is **/newtest/$1.jpg**, when a user requests **/test/11.jpg**, **$1** is replaced by **11**, so the requested URL after redirection is **/newtest/11.jpg**.
    
    **Range**
    N/A
    **Default Value**
    N/A
  rules.[N].actions.[N].request_url_rewrite.redirect_host
    string    **Definition**
    Domain name to which client requests are redirected.
    **Constraints**
    N/A
    **Range**
    - Enter 1 to 255 characters.
    - Start with http:// or https://.
    
    **Default Value**
    Acceleration domain name.
  rules.[N].actions.[N].request_url_rewrite.execution_mode
    string    **Definition**
    Action.
    **Constraints**
    N/A
    **Range**
    - redirect: If the requested URL matches this rule, the request is redirected to the target URL. After this rule is executed, if other rules exist, CDN continues to execute these rules.
    - break: If the requested URL matches this rule, the request is redirected to the target URL. After this rule is executed, CDN does not execute any other rules and returns status code 200. You cannot set the redirection host or status code.
    
    **Default Value**
    N/A
  rules.[N].actions.[N].request_url_rewrite.inherit_param
    string    **Definition**
    Whether the redirection URL carries request parameters.
    **Constraints**
    N/A
    **Range**
    - **on**: carried
    - **off**: not carried
    
    **Default Value**
    **on**: carried
  rules.[N].actions.[N].browser_cache_rule.cache_type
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
  rules.[N].actions.[N].browser_cache_rule.ttl
    integer    **Definition**
    Cache TTL.
    **Constraints**
    - The maximum cache TTL is 365 days.
    - This parameter is mandatory when the cache effective type is set to **ttl**.
    
    **Range**
    N/A
    **Default Value**
    N/A
  rules.[N].actions.[N].browser_cache_rule.ttl_unit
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
  rules.[N].actions.[N].error_code_cache.[N].code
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
  rules.[N].actions.[N].error_code_cache.[N].ttl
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
  "rules": [
    {
      "conditions": {
        "match": {
          "criteria": [
            {
              "case_sensitive": false,
              "match_pattern": [
                "HTTP"
              ],
              "match_target_name": "example",
              "match_target_type": "scheme",
              "match_type": "contains",
              "negate": false
            }
          ],
          "logic": "and"
        }
      },
      "name": "example",
      "priority": 1,
      "rule_id": "example***********************id",
      "status": "on"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
