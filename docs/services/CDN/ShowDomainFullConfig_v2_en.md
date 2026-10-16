# ShowDomainFullConfig

This API is used to query the domain name configuration. You can query the service type, service area, remarks, IPv6, origin protocol, origin URL rewriting, advanced origin, range request, redirect from origin, ETag verification, origin response timeout, origin request header, HTTPS, TLS version, force redirect, HSTS, HTTP/2, OCSP stapling, QUIC, cache rule, status code cache TTL, referer validation, IP ACL, User-Agent ACL, token authentication, remote authentication, IP access frequency, HTTP header, custom error page, smart compression, request rate limiting, WebSocket, video seek, origin SNI, access URL rewriting, browser cache TTL, geo-blocking settings, client certificate, and TLS version and cipher suite settings.

- Service: CDN (CDN)
- API Version: v2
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
  --show_special_configs
    optional    string    query    To query the values of the primary and secondary authentication keys, set this parameter to **auth_key**.
```

## Examples

```bash
hcloud CDN ShowDomainFullConfig/v2 --cli-profile=profileName --domain_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configs": {
    "access_area_filter": [
      {
        "area": "CN_IN,AU",
        "content_type": "all",
        "exception_ip": "0.0.0.0",
        "type": "black"
      }
    ],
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
    "cache_rules": [
      {
        "follow_origin": "off",
        "match_type": "file_extension",
        "match_value": ".zip",
        "priority": 1,
        "ttl": 0,
        "ttl_unit": "h",
        "url_parameter_type": "del_params",
        "url_parameter_value": "test_param"
      }
    ],
    "cache_url_parameter_filter": {
      "type": "del_params",
      "value": "key1;key2"
    },
    "client_cert": {
      "hosts": "www.example.com",
      "status": "on",
      "trusted_cert": "certificate_example"
    },
    "compress": {
      "status": "off"
    },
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
            "ip_or_domain": "www.example.com",
            "obs_bucket_type": "public",
            "sources_type": "domain"
          }
        ],
        "match_pattern": "/test",
        "match_type": "file_path",
        "priority": 1
      }
    ],
    "flow_limit_strategy": [
      {
        "alarm_percent_threshold": "80",
        "ban_time": "1440",
        "item_type": "bandwidth",
        "limit_value": "10000000",
        "strategy_type": "instant"
      }
    ],
    "force_redirect": {
      "status": "on",
      "type": "http"
    },
    "http_response_header": [],
    "https": {
      "https_status": "off"
    },
    "https_tls_version": {
      "cipher_suite_group": "strict",
      "tls_version": "TLSv1.2,TLSv1.3"
    },
    "ip_filter": {
      "type": "black",
      "value": "192.168.0.0"
    },
    "ipv6_accelerate": 1,
    "origin_follow302_status": "off",
    "origin_protocol": "follow",
    "origin_receive_timeout": 30,
    "origin_request_header": [],
    "referer": {
      "include_empty": true,
      "type": "black",
      "value": "192.168.0.0"
    },
    "remote_auth": {
      "remote_auth_rules": {
        "add_custom_args_rules": [
          {
            "key": "http_host",
            "type": "nginx_preset_var",
            "value": "$http_host"
          }
        ],
        "add_custom_headers_rules": [
          {
            "key": "http_host",
            "type": "nginx_preset_var",
            "value": "$http_host"
          }
        ],
        "auth_failed_status": "403",
        "auth_server": "https://1.1.1.1",
        "auth_success_status": "200",
        "file_type_setting": "all",
        "request_method": "GET",
        "reserve_args": "string",
        "reserve_args_setting": "reserve_all_args",
        "reserve_headers": "sf",
        "reserve_headers_setting": "reserve_specific_headers",
        "response_status": "403",
        "specified_file_type": "string",
        "timeout": 500,
        "timeout_action": "pass"
      },
      "remote_authentication": "on"
    },
    "request_limit_rules": [
      {
        "limit_rate_after": 1024,
        "limit_rate_value": 50,
        "status": "on",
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
        "redirect_status_code": 301,
        "redirect_url": "/test/index.html"
      }
    ],
    "slice_etag_status": "off",
    "sni": {
      "server_name": "test.example.com",
      "status": "on"
    },
    "sources": [
      {
        "http_port": 80,
        "https_port": 443,
        "origin_addr": "www.example.com",
        "origin_type": "ipaddr",
        "priority": 70
      }
    ],
    "url_auth": {
      "status": "off"
    },
    "video_seek": {
      "enable_flv_by_time_seek": true,
      "enable_video_seek": true,
      "end_parameter": "end",
      "start_parameter": "start"
    },
    "websocket": {
      "status": "off",
      "timeout": 60
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
