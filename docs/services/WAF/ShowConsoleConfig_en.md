# ShowConsoleConfig

This API is used to query the features available at specific site.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/config/console`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    **Definition**
    Region ID. If this parameter is not specified, only basic data is queried.
    **Constraints**
    Region IDs supported by Huawei Cloud.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud WAF ShowConsoleConfig --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  eps
    boolean    Whether EPS is supported. **false**: not supported; **true**: supported.
  tls
    boolean    Whether TLS v1.0, TLS v1.1, or TLS v1.2 is supported. TLS v1.0 is used by default. **false**: not supported; **true**: supported.
  ipv6
    boolean    Whether IPv6 is supported. **false**: not supported; **true**: supported.
  alert
    boolean    Whether alarms are supported. **false**: not supported; **true**: supported.
  custom
    boolean    Whether precise protection is supported. **false**: not supported; **true**: supported.
  elb_mode
    boolean    Whether the ELB mode is supported. **false**: not supported; **true**: supported.
  event_lts
    boolean    Whether LTS logging is supported. **false**: not supported; **true**: supported.
  multi_dns
    boolean    Whether multiple DNS resolution is supported. **false**: not supported; **true**: supported.
  search_ip
    boolean    Whether IP addresses can be searched. **false**: not supported; **true**: supported.
  cc_enhance
    boolean    Whether CC attack defense enhancement is supported. **false**: not supported; **true**: supported.
  cname_switch
    boolean    Whether CNAME switchover is supported. **false**: not supported; **true**: supported.
  custom_block
    boolean    Whether the custom block page is supported. **false**: not supported; **true**: supported.
  advanced_ignore
    boolean    Whether false alarm masking is supported. **false**: not supported; **true**: supported.
  js_crawler_enable
    boolean    Whether JavaScript anti-crawler is supported. **false**: not supported; **true**: supported.
  deep_decode_enable
    boolean    Whether the deep inspection in basic web protection is supported. **false**: not supported; **true**: supported.
  overview_bandwidth
    boolean    Whether the bandwidth statistics on dashboard are supported. **false**: not supported; **true**: supported.
  proxy_use_oldcname
    boolean    Whether the old CNAME can be used for resolution. **false**: not supported; **true**: supported.
  check_all_headers_enable
    boolean    Whether all headers can be checked. **false**: not supported; **true**: supported.
  geoip_enable
    boolean    Whether geolocation access control is supported. **false**: not supported; **true**: supported.
  load_balance_enable
    boolean    Whether load balancing configuration for domain name access is supported. **false**: not supported; **true**: supported.
  ipv6_protection_enable
    boolean    Whether IPv6 protection is supported. **false**: not supported; **true**: supported.
  policy_sharing_enable
    boolean    Whether policy sharing is supported. **false**: not supported; **true**: supported.
  ip_group
    boolean    Whether IP address groups are supported. **false**: not supported; **true**: supported.
  robot_action_enable
    boolean    Whether anti-crawler is supported. **false**: not supported; **true**: supported.
  http2_enable
    boolean    Whether HTTP/2 is supported. **false**: not supported; **true**: supported.
  timeout_config_enable
    boolean    Whether timeout configuration is supported. **false**: not supported; **true**: supported.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "advanced_ignore": true,
  "alert": true,
  "cc_enhance": true,
  "check_all_headers_enable": true,
  "cname_switch": true,
  "custom": true,
  "custom_block": true,
  "deep_decode_enable": true,
  "elb_mode": true,
  "eps": true,
  "event_lts": true,
  "geoip_enable": true,
  "http2_enable": true,
  "ip_group": true,
  "ipv6": true,
  "ipv6_protection_enable": true,
  "js_crawler_enable": true,
  "load_balance_enable": true,
  "multi_dns": true,
  "overview_bandwidth": true,
  "policy_sharing_enable": true,
  "proxy_use_oldcname": false,
  "robot_action_enable": true,
  "search_ip": true,
  "timeout_config_enable": true,
  "tls": true
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
