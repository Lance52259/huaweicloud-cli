# CreateDomain

This API is used to create a domain name.

- Service: CDN (CDN)
- API Version: v2
- Request: `POST /v1.0/cdn/domains`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain.business_type
    required    string    body    **Definition**
    Service type of the domain name.
    **Constraints**
    N/A
    **Range**
    - **web**: website acceleration
    - **download**: file download acceleration
    - **video**: on-demand service acceleration
    - **wholeSite**: whole site acceleration
    
    **Default Value**
    N/A
  --domain.domain_name
    required    string    body    **Definition**
    Acceleration domain name.
    > If a wildcard domain name is added, all its secondary domain names support CDN acceleration by default.
    
    **Constraints**
    An acceleration domain name must be unique.
    **Range**
    - A domain name can contain up to 200 characters.
    - A domain name can contain only letters, digits, hyphens (-), and periods (.). It cannot start or end with a hyphen or period.
    - Wildcard characters (\*) are supported. A wildcard domain name must start with a wildcard character (\*).
    - Each domain name label (for example, \*\*\* in \*\*\*.\*\*\*.com) can contain up to 63 characters.
    
    **Default Value**
    N/A
  --domain.sources.[N].ip_or_domain
    required    string    body    **Definition**
    IP address or domain name of the origin server.
    **Constraints**
    Internal IP addresses are not supported.
    **Range**
    N/A
    **Default Value**
    N/A
  --domain.sources.[N].origin_type
    required    string    body    **Definition**
    Origin server type.
    **Constraints**
    N/A
    **Range**
    - **ipaddr**: IP address
    - **domain**: origin server domain name
    - **obs_bucket**: OBS bucket domain name
    
    **Default Value**
    N/A
  --domain.configs.bandwidth_alarm_strategy.status
    optional    string    body    **Definition**
    Whether the bandwidth alarm feature is enabled.
    **Constraints**
    N/A
    **Range**
    - **on**: enabled
    - **off**: disabled
    
    **Default Value**
    **off**: disabled
  --domain.configs.bandwidth_alarm_strategy.value
    optional    integer    body    **Definition**
    Bandwidth alarm threshold, in bit/s.
    **Constraints**
    - This parameter is mandatory when **status** is set to **on**.
    
    **Range**
    1000000 to 10000000000000
    **Default Value**
    N/A
  --domain.configs.error_code_cache.[N].code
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
  --domain.configs.error_code_cache.[N].ttl
    optional    integer    body    **Definition**
    Error code cache TTL.
    **Constraints**
    N/A
    **Range**
    0 to 31536000, in seconds.
    > The cache TTL of 3*XX* or 416 status codes ranges from 0s to 20s.
    
    **Default Value**
    N/A
  --domain.configs.flow_limit_strategy.[N].alarm_percent_threshold
    optional    integer    body    **Definition**
    Usage alarm threshold. When the domain name usage reaches this threshold, an alarm is sent.
    **Constraints**
    N/A
    **Range**
    10 to 90.
    **Default Value**
    N/A
  --domain.configs.flow_limit_strategy.[N].ban_time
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
  --domain.configs.flow_limit_strategy.[N].item_type
    optional    string    body    **Definition**
    Usage cap type.
    **Constraints**
    N/A
    **Range**
    - bandwidth: bandwidth cap, in bit/s.
    - traffic: traffic cap, in byte.
    
    **Default Value**
    N/A
  --domain.configs.flow_limit_strategy.[N].limit_value
    optional    integer    body    **Definition**
    Usage cap. When the usage of a domain name reaches this cap, CDN will be disabled for it.
    **Constraints**
    N/A
    **Range**
    The value must be a positive integer.
    **Default Value**
    N/A
  --domain.configs.flow_limit_strategy.[N].strategy_type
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
  --domain.configs.ip_filter.type
    optional    string    body    IP ACL type. **off**: Disable the IP ACL. **black**: IP address blacklist. **white**: IP address whitelist.
  --domain.configs.ip_filter.value
    optional    string    body    IP address blacklist or whitelist. This parameter is optional when **type** is set to **off**. A list contains up to 500 IP addresses and subnets, which are separated by commas (,). IPv6 addresses are supported. Duplicate IP addresses and IP address segments will be removed. Addresses with wildcard characters are not supported, for example, 192.168.0.*.
  --domain.enterprise_project_id
    optional    string    body    **Definition**
    Enterprise project ID. Obtain the enterprise project ID by calling the ListEnterpriseProject API of EPS.
    **Constraints**
    This parameter indicates the ID of the enterprise project to which the resource to be queried belongs. It is valid only when the enterprise project function is enabled. The value **all** indicates all projects.
    
    **Range**
    N/A
    **Default Value**
    N/A
  --domain.origin_protocol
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
  --domain.service_area
    optional    string    body    **Definition**
    Service area of the domain name.
    **Constraints**
    If the service area is Chinese mainland or global, the domain name must be licensed by the MIIT.
    **Range**
    - **mainland_china**: Chinese mainland
    - **outside_mainland_china**: outside the Chinese mainland
    - **global**: global
    
    **Default Value**
    mainland_china
  --domain.sources.[N].active_standby
    optional    integer    body    **Definition**
    Whether the origin server is primary or standby. The primary origin server has higher priority than the standby origin server. CDN PoPs preferentially pull content from the primary origin server.
    >- The default priority of the primary origin server is 70, and that of the standby origin server is 30.
    
    **Constraints**
    - At least **priority** or **active_standby** must be specified. If both are specified, **priority** takes precedence.
    
    **Range**
    - **1**: primary origin server.
    - **0**: standby origin server.
    
    **Default Value**
    N/A
  --domain.sources.[N].domain_id
    optional    string    body    **Definition**
    Acceleration domain name ID, which is automatically generated by the system. You do not need to specify this parameter when creating a domain name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --domain.sources.[N].enable_obs_web_hosting
    optional    integer    body    **Definition**
    Whether to enable static website hosting. If your origin server is an OBS bucket with static website hosting configured on OBS, enable this function on CDN to allow clients to access hosted static websites.
    > After this function is enabled, CDN adds the **website** field to the bucket (origin server) address. If the address already contains this field, this parameter does not take effect.
    **Constraints**
    - This parameter is mandatory when the origin server type is **obs_bucket**.
    - This function can be enabled only when static website hosting has been enabled for the OBS bucket (origin server). Otherwise, services will be affected.
    
    **Range**
    - **0**: disabled
    - **1**: enabled
    
    **Default Value**
    **0**: disabled
  --domain.sources.[N].host_name
    optional    string    body    **Definition**
    Host header.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    Acceleration domain name.
  --domain.sources.[N].http_port
    optional    integer    body    **Definition**
    HTTP port.
    **Constraints**
    N/A
    **Range**
    1 to 65535
    **Default Value**
    80
  --domain.sources.[N].https_port
    optional    integer    body    **Definition**
    HTTPS port.
    **Constraints**
    N/A
    **Range**
    1 to 65535
    **Default Value**
    443
  --domain.sources.[N].obs_bucket_type
    optional    string    body    **Definition**
    OBS pull authentication status. This function applies when an OBS bucket is used as an origin server. Enable the function if access to the bucket requires authentication. In this way, CDN PoPs carry the authentication information during origin pull. If the information does not match the OBS bucket, origin pull fails, preventing unauthorized traffic theft.
    **Constraints**
    Mandatory when the origin server is an OBS bucket.
    **Range**
    - **private**: enabled
    - **public**: disabled
    
    **Default Value**
    public
  --domain.sources.[N].priority
    optional    integer    body    **Definition**
    Origin server priority. A larger value indicates a higher priority. When creating a domain name, you can use this parameter instead of **active_standby** to specify the origin server priority.
    **Constraints**
    - At least **priority** or **active_standby** must be specified. If both are specified, **priority** takes precedence.
    - Up to six different priorities can be configured.
    
    **Range**
    1 to 1000
    **Default Value**
    N/A
  --domain.sources.[N].weight
    optional    integer    body    **Definition**
    Weight. A larger value indicates that content is pulled from this origin server more frequently. If there are multiple origin servers with the same priority, the weight determines the proportion of content pulled from each origin server.
    **Constraints**
    N/A
    **Range**
    1 to 100
    **Default Value**
    50
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN CreateDomain/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN CreateDomain/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "domain": {
      "business_type": "web",
      "configs": {
        "bandwidth_alarm_strategy": {
          "status": "string",
          "value": 0
        },
        "error_code_cache": [
          {
            "code": 403,
            "ttl": 60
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
        "ip_filter": {
          "type": "string",
          "value": "string"
        }
      },
      "domain_name": "www.example2.com",
      "enterprise_project_id": "string",
      "origin_protocol": "string",
      "service_area": "mainland_china",
      "sources": [
        {
          "active_standby": 1,
          "domain_id": "ab1234a*********************g56",
          "enable_obs_web_hosting": 0,
          "host_name": "string",
          "http_port": 0,
          "https_port": 0,
          "ip_or_domain": "10.62.53.75",
          "obs_bucket_type": "string",
          "origin_type": "ipaddr",
          "priority": 70,
          "weight": 50
        }
      ]
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN CreateDomain/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  domain.id
    string    Specifies the accelerated domain name ID.
  domain.domain_name
    string    Specifies the accelerated domain name.
  domain.business_type
    string    Specifies the service type of the domain name. Possible values: **web** (static acceleration), **download** (download acceleration), **video** (streaming media acceleration), and **wholeSite** (whole site acceleration).
  domain.service_area
    string    Specifies the scope of the CDN service. Possible values: **mainland_china** (Chinese mainland), **outside_mainland_china** (outside the Chinese mainland), and **global** (global).
  domain.user_domain_id
    string    Specifies the domain ID of the domain name's owner.
  domain.domain_status
    string    Specifies the status of the accelerated domain name. Possible values: **online** (CDN enabled), **offline** (CDN disabled), **configuring** (being configured) **configure_failed** (configuration failed), **checking** (being reviewed), **check_failed** (rejected after review), and **deleting** (deleting).
  domain.cname
    string    Specifies the CNAME record of the accelerated domain name.
  domain.sources.[N].domain_id
    string    Domain name ID.
  domain.sources.[N].ip_or_domain
    string    Non-intranet IP address or domain name of the origin server.
  domain.sources.[N].origin_type
    string    Origin server type. Possible values: **ipaddr** (origin server IP address), **domain** (origin server domain name), and **obs_bucket** (OBS bucket domain name).
  domain.sources.[N].obs_bucket_type
    string    OBS bucket type.
      - **private**: private bucket (Users except those authorized by the bucket ACL do not have the permission to access the bucket.)
      - **public**: public bucket (Any user can read objects in the bucket.)
  domain.sources.[N].active_standby
    integer    Whether the origin server is primary or standby. Possible values: **1** (primary) and **0** (standby).
  domain.sources.[N].enable_obs_web_hosting
    integer    Whether static hosting is enabled for an OBS bucket. Possible values: **0** (disabled) and **1** (enabled). This parameter is passed only when **origin_type** is set to **obs_bucket**.
  domain.domain_origin_host.domain_id
    string    Domain name ID.
  domain.domain_origin_host.origin_host_type
    string    Host type. Possible values: **accelerate** (Select the acceleration domain name as the retrieval host domain name), **customize** (Use the user-defined domain name as the retrieval host domain name).
  domain.domain_origin_host.customize_domain
    string    Custom domain name of the retrieval host.
  domain.https_status
    integer    Whether HTTPS is enabled for acceleration. Possible values:
    - **0**: disabled
    - **1**: enabled
  domain.create_time
    integer    Specifies the time when the domain name was created. The value is the number of milliseconds since the UNIX epoch (Jan 1, 1970).
  domain.modify_time
    integer    Specifies the time when the domain name was modified. The value is the number of milliseconds since the UNIX epoch (Jan 1, 1970).
  domain.disabled
    integer    Specifies whether the domain is banned. Possible values: **0** (not banned) and **1** (banned).
  domain.locked
    integer    Specifies whether the domain is locked. Possible values: **0** (not locked) and **1** (locked).
  domain.range_status
    string    Whether range requests are supported. Possible values:
    - **on**: supported
    - **off**: not supported
  domain.follow_status
    string    Status of 302 redirect. Possible values:
    - **on**: enabled
    - **off**: disabled
  domain.origin_status
    string    Origin pull status. Possible values:
    - **on**: enabled
    - **off**: disabled
  domain.auto_refresh_preheat
    integer    Specifies whether automatic refreshing and preheating are enabled. Possible values: **0** (disabled) and **1** (enabled).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domain": {
    "auto_refresh_preheat": 0,
    "business_type": "web",
    "cname": "example1.example2.example3.com.c.example4.com",
    "create_time": 1513152634467,
    "disabled": 0,
    "domain_name": "example11.example2.example3.com",
    "domain_origin_host": {
      "customize_domain": "example5.example6.com",
      "domain_id": "ff80*************************07b",
      "origin_host_type": "customize"
    },
    "domain_status": "configuring",
    "follow_status": "off",
    "https_status": 0,
    "id": "ff80*************************07b",
    "locked": 0,
    "modify_time": 1513152634467,
    "origin_status": "on",
    "range_status": "off",
    "service_area": "mainland_china",
    "sources": [
      {
        "active_standby": 1,
        "domain_id": "ff80*************************07b",
        "ip_or_domain": "1.2.3.4",
        "origin_type": "ipaddr"
      }
    ],
    "user_domain_id": "38***********************5024dcb"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
