# UpdateFullRule

This API is used to update all rules in the rules engine.

- Service: CDN (CDN)
- API Version: v2
- Request: `POST /v1.0/cdn/configuration/domains/{{domain_name}}/rules/full-update`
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
  --rules.[N].conditions.match.logic
    required    string    body    **Definition**
    Logical operator.
    **Constraints**
    N/A
    **Range**
    - and: AND relationship.
    - or: OR relationship.
    
    **Default Value**
    N/A
  --rules.[N].name
    required    string    body    **Definition**
    Rule name.
    **Constraints**
    N/A
    **Range**
    - The value can contain 1 to 50 characters.
    - Letters, digits, hyphens (-), and underscores (_) are allowed.
    
    **Default Value**
    N/A
  --rules.[N].priority
    required    integer    body    **Definition**
    Rule priority. A larger value indicates a higher priority.
    **Constraints**
    The priority must be unique.
    **Range**
    1 to 1000
    **Default Value**
    N/A
  --rules.[N].status
    required    string    body    **Definition**
    Whether the rule is enabled.
    **Constraints**
    N/A
    **Range**
    - on: enabled.
    - off: disabled.
    
    **Default Value**
    N/A
  --rules.[N].actions.[N].access_control.type
    optional    string    body    **Definition**
    Access control type.
    **Constraints**
    N/A
    **Range**
    - block: Block.
    - trust: Allow.
    
    **Default Value**
    N/A
  --rules.[N].actions.[N].browser_cache_rule.cache_type
    optional    string    body    **Definition**
    Cache effective type.
    **Constraints**
    N/A
    **Range**
    - follow_origin: The cache policy of the origin server, that is, the setting of the Cache-Control header, is used.
    - ttl: The TTL set in this rule is used.
    - never: Browsers do not cache the resources.
    
    **Default Value**
    N/A
  --rules.[N].actions.[N].browser_cache_rule.ttl
    optional    integer    body    **Definition**
    Cache TTL.
    **Constraints**
    - The maximum cache TTL is 365 days.
    - This parameter is mandatory when the cache effective type is set to **ttl**.
    
    **Range**
    N/A
    **Default Value**
    N/A
  --rules.[N].actions.[N].browser_cache_rule.ttl_unit
    optional    string    body    **Definition**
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
  --rules.[N].actions.[N].cache_rule.follow_origin
    optional    string    body    **Definition**
    Source of the cache TTL, that is, whether CDN PoPs use the cache TTL set on the origin server or that set in cache rules on CDN.
    **Constraints**
    N/A
    **Range**
    - on: CDN PoPs use the TTL set on the origin server.
    - off: CDN PoPs use the TTL set in cache rules.
    - min_ttl: CDN PoPs use the shorter TTL between the TTL set on the origin server and that in cache rules.
    
    **Default Value**
    off
  --rules.[N].actions.[N].cache_rule.force_cache
    optional    string    body    **Definition**
    Forcible cache. Specify whether CDN PoP cache ignores the no-cache, private, and no-store fields in the Cache-Control response header sent from the origin server.
    **Constraints**
    Forcible cache is used together with cache TTL source. For details about the restrictions and configuration effect, see section "PoP Cache Rules" in the User Guide of CDN.
    **Range**
    - on: enabled.
    - off: disabled.
    
    **Default Value**
    off
  --rules.[N].actions.[N].cache_rule.ttl
    optional    integer    body    **Definition**
    TTL of a resource cached on CDN PoPs.
    **Constraints**
    Up to 365 days.
    **Range**
    N/A
    **Default Value**
    N/A
  --rules.[N].actions.[N].cache_rule.ttl_unit
    optional    string    body    **Definition**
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
  --rules.[N].actions.[N].error_code_cache.[N].code
    optional    integer    body    **Definition**
    Error codes to cache.
    **Constraints**
    N/A
    **Range**
    - 3xx: 301, 302
    - 4xx: 400, 403, 404, 405, 414
    - 5xx: 501, 502, 503, 504
    
    **Default Value**
    N/A
  --rules.[N].actions.[N].error_code_cache.[N].ttl
    optional    integer    body    **Definition**
    Error code cache TTL.
    **Constraints**
    N/A
    **Range**
    0 to 31,536,000, in seconds.
    > The cache TTL of 3XX status codes ranges from 0s to 20s.
    
    **Default Value**
    N/A
  --rules.[N].actions.[N].flexible_origin.[N].bucket_access_key
    optional    string    body    **Definition**
    Access key of the third-party bucket.
    **Constraints**
    Mandatory when the origin server is a third-party bucket.
    **Range**
    N/A
    **Default Value**
    N/A
  --rules.[N].actions.[N].flexible_origin.[N].bucket_name
    optional    string    body    **Definition**
    Name of the third-party bucket.
    **Constraints**
    Mandatory when the origin server is a third-party bucket.
    **Range**
    N/A
    **Default Value**
    N/A
  --rules.[N].actions.[N].flexible_origin.[N].bucket_region
    optional    string    body    **Definition**
    Region of the third-party bucket.
    **Constraints**
    Mandatory when the origin server is a third-party bucket.
    **Range**
    N/A
    **Default Value**
    N/A
  --rules.[N].actions.[N].flexible_origin.[N].bucket_secret_key
    optional    string    body    **Definition**
    Secret key of the third-party bucket.
    **Constraints**
    Mandatory when the origin server is a third-party bucket.
    **Range**
    N/A
    **Default Value**
    N/A
  --rules.[N].actions.[N].flexible_origin.[N].host_name
    optional    string    body    **Definition**
    Host header.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    Acceleration domain name.
  --rules.[N].actions.[N].flexible_origin.[N].http_port
    optional    integer    body    **Definition**
    HTTP port.
    **Constraints**
    N/A
    **Range**
    1 to 65,535.
    **Default Value**
    80
  --rules.[N].actions.[N].flexible_origin.[N].https_port
    optional    integer    body    **Definition**
    HTTPS port.
    **Constraints**
    N/A
    **Range**
    1 to 65,535.
    **Default Value**
    443
  --rules.[N].actions.[N].flexible_origin.[N].ip_or_domain
    optional    string    body    **Definition**
    IP address or domain name of the origin server.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --rules.[N].actions.[N].flexible_origin.[N].obs_bucket_type
    optional    string    body    **Definition**
    OBS bucket type.
    **Constraints**
    Mandatory when the origin server is an OBS bucket.
    **Range**
    - private: private bucket.
    - public: public bucket.
    
    **Default Value**
    public
  --rules.[N].actions.[N].flexible_origin.[N].origin_protocol
    optional    string    body    **Definition**
    Request protocol for CDN origin pull.
    **Constraints**
    N/A
    **Range**
    - follow: same as user.
    - http: HTTP.
    - https: HTTPS.
    
    **Default Value**
    http
  --rules.[N].actions.[N].flexible_origin.[N].priority
    optional    integer    body    **Definition**
    Priority. A larger value indicates a higher priority.
    **Constraints**
    N/A
    **Range**
    1 to 100.
    **Default Value**
    N/A
  --rules.[N].actions.[N].flexible_origin.[N].sources_type
    optional    string    body    **Definition**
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
  --rules.[N].actions.[N].flexible_origin.[N].weight
    optional    integer    body    **Definition**
    Weight. A larger value indicates that content is pulled from this origin server more frequently. If there are multiple origin servers with the same priority, the weight determines the proportion of content pulled from each origin server.
    **Constraints**
    N/A
    **Range**
    1 to 100.
    **Default Value**
    N/A
  --rules.[N].actions.[N].http_response_header.[N].action
    optional    string    body    Operation type of the HTTP response header. The value can be **set** or **delete**.
  --rules.[N].actions.[N].http_response_header.[N].name
    optional    string    body    HTTP response header. Possible values: **Content-Disposition**, **Content-Language**, **Access-Control-Allow-Origin**, **Access-Control-Allow-Methods**, **Access-Control-Max-Age**, **Access-Control-Expose-Headers**, or custom headers. A header contains 1 to 100 characters, including letters, digits, and hyphens (-), and starts with a letter.
  --rules.[N].actions.[N].http_response_header.[N].value
    optional    string    body    Value of the HTTP response header. A value contains 1 to 256 characters, including letters, digits, and special characters (.-_*#!%&+|^~'"/:;,=@?).
  --rules.[N].actions.[N].origin_request_header.[N].action
    optional    string    body    Operation type of the retrieval request header. Possible values: **delete** and **set**. A request header field can only be deleted or set. **set**: If the header does not exist in the original retrieval request, add the header before setting its value.
  --rules.[N].actions.[N].origin_request_header.[N].name
    optional    string    body    Name of a retrieval request header. It contains 1 to 64 characters, including letters, digits, and hyphens (-).
  --rules.[N].actions.[N].origin_request_header.[N].value
    optional    string    body    Value of the retrieval request header. This parameter is optional for the delete operation. The value contains 1 to 512 characters. Variables, for example, *$client_ip* and *$remote_port*, are not supported.
  --rules.[N].actions.[N].origin_request_url_rewrite.rewrite_type
    optional    string    body    **Definition**
    Rewrite method.
    **Constraints**
    N/A
    **Range**
    - simple: exact.
    - wildcard: capturing.
    - regex: regular expression. (for whitelisted customers only. Submit a service ticket to enable this function.)
    
    **Default Value**
    N/A
  --rules.[N].actions.[N].origin_request_url_rewrite.source_url
    optional    string    body    **Definition**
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
  --rules.[N].actions.[N].origin_request_url_rewrite.target_url
    optional    string    body    **Definition**
    URI after rewrite.
    **Constraints**
    **Range**
    - Enter 1 to 256 characters.
    - A URI starts with a slash (/) and does not contain http://, https://, or the domain name.
    
    > The nth wildcard (*) field can be captured by $n, where n = 1, 2, 3, .... Example: /newtest/$1/$2.jpg.
    
    **Default Value**
    N/A
  --rules.[N].actions.[N].request_limit_rule.limit_rate_after
    optional    integer    body    **Definition**
    Rate limit condition.
    > For example, type=size,limit_rate_after=50 indicates that the speed is limited to the value of limit_rate_value after 50 bytes are transmitted.
    
    **Constraints**
    N/A
    **Range**
    0 to 1,073,741,824, in bytes.
    **Default Value**
    N/A
  --rules.[N].actions.[N].request_limit_rule.limit_rate_value
    optional    integer    body    **Definition**
    Rate limit, that is, the maximum access speed after the rate limit is reached.
    **Constraints**
    N/A
    **Range**
    0 to 104,857,600, in bit/s.
    **Default Value**
    N/A
  --rules.[N].actions.[N].request_url_rewrite.execution_mode
    optional    string    body    **Definition**
    Action.
    **Constraints**
    N/A
    **Range**
    - redirect: If the requested URL matches this rule, the request is redirected to the target URL. After this rule is executed, if other rules exist, CDN continues to execute these rules.
    - break: If the requested URL matches this rule, the request is redirected to the target URL. After this rule is executed, CDN does not execute any other rules and returns status code 200. You cannot set the redirection host or status code.
    
    **Default Value**
    N/A
  --rules.[N].actions.[N].request_url_rewrite.inherit_param
    optional    string    body    **Definition**
    Whether the redirection URL carries request parameters.
    **Constraints**
    N/A
    **Range**
    - **on**: carried
    - **off**: not carried
    
    **Default Value**
    **on**: carried
  --rules.[N].actions.[N].request_url_rewrite.redirect_host
    optional    string    body    **Definition**
    Domain name to which client requests are redirected.
    **Constraints**
    N/A
    **Range**
    - Enter 1 to 255 characters.
    - Start with http:// or https://.
    
    **Default Value**
    Acceleration domain name.
  --rules.[N].actions.[N].request_url_rewrite.redirect_status_code
    optional    integer    body    **Definition**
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
  --rules.[N].actions.[N].request_url_rewrite.redirect_url
    optional    string    body    **Definition**
    Redirection URL.
    **Constraints**
    - A target URL starts with a slash (/) and does not contain **http://**, **https://**, or the domain name. Example: **/test/index.html**.
    - When the match type is set to full path, the wildcard (\*) can be captured by **$1**. For example, if the content is **/test/\*.jpg** and the redirection URL is **/newtest/$1.jpg**, when a user requests **/test/11.jpg**, **$1** is replaced by **11**, so the requested URL after redirection is **/newtest/11.jpg**.
    
    **Range**
    N/A
    **Default Value**
    N/A
  --rules.[N].actions.[N].request_url_rewrite.rewrite_type
    optional    string    body    **Definition**
    Rewrite method.
    **Constraints**
    - The **regex** option is a controlled feature and is available only to whitelisted users.
    
    **Range**
    - **simple**: exact
    - **regex**: regular expression
    
    **Default Value**
    **simple**: exact
  --rules.[N].actions.[N].request_url_rewrite.source_url
    optional    string    body    **Definition**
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
  --rules.[N].conditions.match.criteria.[N].case_sensitive
    optional    boolean    body    **Definition**
    Case insensitive or not.
    **Constraints**
    N/A
    **Range**
    - true: case sensitive.
    - false: case-insensitive.
    
    **Default Value**
    false
  --rules.[N].conditions.match.criteria.[N].logic
    optional    string    body    **Definition**
    Nested condition logic operator.
    **Constraints**
    N/A
    **Range**
    - and: AND relationship.
    - or: OR relationship.
    
    **Default Value**
    N/A
  --rules.[N].conditions.match.criteria.[N].match_pattern.[N]
    optional    array<string>    body    **Definition**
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
  --rules.[N].conditions.match.criteria.[N].match_target_name
    optional    string    body    **Definition**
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
  --rules.[N].conditions.match.criteria.[N].match_target_type
    optional    string    body    **Definition**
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
  --rules.[N].conditions.match.criteria.[N].match_type
    optional    string    body    **Definition**
    Match algorithm.
    **Constraints**
    N/A
    **Range**
    contains：Any condition specified in match_pattern is matched.
    **Default Value**
    N/A
  --rules.[N].conditions.match.criteria.[N].negate
    optional    boolean    body    **Definition**
    Whether to perform negation. This parameter is used together with match_type. For example, if negate is set to true and match_type is set to contains, the actual service logic is converted to not_contains.
    **Constraints**
    N/A
    **Range**
    - true: negated.
    - false: not negated.
    
    **Default Value**
    false
  --rules.[N].rule_id
    optional    string    body    **Definition**
    Rule ID, which can be obtained by calling the API for listing rules in the rules engine.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN UpdateFullRule/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN UpdateFullRule/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "rules": [
      {
        "actions": [
          {
            "access_control": {
              "type": "string"
            },
            "browser_cache_rule": {
              "cache_type": "ttl",
              "ttl": 20,
              "ttl_unit": "h"
            },
            "cache_rule": {
              "follow_origin": "string",
              "force_cache": "string",
              "ttl": 0,
              "ttl_unit": "string"
            },
            "error_code_cache": [
              {
                "code": 403,
                "ttl": 60
              }
            ],
            "flexible_origin": [
              {
                "bucket_access_key": "string",
                "bucket_name": "string",
                "bucket_region": "string",
                "bucket_secret_key": "string",
                "host_name": "string",
                "http_port": 0,
                "https_port": 0,
                "ip_or_domain": "string",
                "obs_bucket_type": "string",
                "origin_protocol": "string",
                "priority": 0,
                "sources_type": "string",
                "weight": 1
              }
            ],
            "http_response_header": [
              {
                "action": "string",
                "name": "string",
                "value": "string"
              }
            ],
            "origin_request_header": [
              {
                "action": "set",
                "name": "header",
                "value": "value"
              }
            ],
            "origin_request_url_rewrite": {
              "rewrite_type": "string",
              "source_url": "string",
              "target_url": "string"
            },
            "request_limit_rule": {
              "limit_rate_after": 1024,
              "limit_rate_value": 0
            },
            "request_url_rewrite": {
              "execution_mode": "redirect",
              "inherit_param": "string",
              "redirect_host": "http://www.example.com",
              "redirect_status_code": 301,
              "redirect_url": "/test/index.html",
              "rewrite_type": "simple",
              "source_url": "string"
            }
          }
        ],
        "conditions": {
          "match": {
            "criteria": [
              {
                "case_sensitive": true,
                "logic": "string",
                "match_pattern": [
                  {}
                ],
                "match_target_name": "string",
                "match_target_type": "string",
                "match_type": "string",
                "negate": true
              }
            ],
            "logic": "string"
          }
        },
        "name": "string",
        "priority": 0,
        "rule_id": "string",
        "status": "string"
      }
    ]
  },
  "path": {
    "domain_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN UpdateFullRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
