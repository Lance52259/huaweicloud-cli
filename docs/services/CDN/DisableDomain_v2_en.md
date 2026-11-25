# DisableDomain

This API is used to disable CDN for a domain name.

- Service: CDN (CDN)
- API Version: v2
- Request: `PUT /v1.0/cdn/domains/{{domain_id}}/disable`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Domain name ID.
  --enterprise_project_id
    optional    string    query    Enterprise project that the domain name to be modified belongs to. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
```

## Examples

```bash
hcloud CDN DisableDomain/v2 --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  domain.id
    string    **Definition**
    Domain name ID.
    **Constraints**
    N/A
    **Range**
    N/A
  domain.domain_name
    string    **Definition**
    Domain name.
    **Constraints**
    N/A
    **Range**
    N/A
  domain.business_type
    string    Specifies the service type of the domain name. Possible values: **web** (website acceleration), **download** (file download acceleration), **video** (VOD acceleration), and **wholeSite** (whole site acceleration).
  domain.user_domain_id
    string    **Definition**
    Domain ID of the domain name's owner.
    **Constraints**
    N/A
    **Range**
    N/A
  domain.domain_status
    string    Specifies the status of the domain name. Possible values: **online** (CDN enabled), **offline** (CDN disabled), **configuring** (being configured), **configure_failed** (configuration failed), **checking** (being reviewed), **check_failed** (review failed), and **deleting** (being deleted).
  domain.cname
    string    **Definition**
    CNAME of the domain name.
    **Constraints**
    N/A
    **Range**
    N/A
  domain.sources.[N].domain_id
    string    **Definition**
    Domain name ID.
    **Constraints**
    N/A
    **Range**
    N/A
  domain.sources.[N].ip_or_domain
    string    **Definition**
    Non-private IP address or domain name of the origin server.
    **Constraints**
    N/A
    **Range**
    N/A
  domain.sources.[N].origin_type
    string    Origin server type. Possible values: **ipaddr** (IP address of the origin server), **domain** (domain name of the origin server), and **obs_bucket** (domain name of an OBS bucket).
  domain.sources.[N].obs_bucket_type
    string    OBS bucket type.
      - **private**: private bucket (Users except those authorized by the bucket ACL do not have the permission to access the bucket.)
      - **public**: public bucket (Any user can read objects in the bucket.)
  domain.sources.[N].active_standby
    integer    Whether the origin server is primary or standby. Possible values: **1** (primary) and **0** (standby). A primary origin server is mandatory, whereas a standby origin server is optional.
  domain.sources.[N].enable_obs_web_hosting
    integer    **Definition**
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
  domain.sources.[N].http_port
    integer    **Definition**
    HTTP port. It defaults to **80**.
    **Constraints**
    N/A
    **Range**
    N/A
  domain.sources.[N].https_port
    integer    **Definition**
    HTTPS port. It defaults to **443**.
    **Constraints**
    N/A
    **Range**
    N/A
  domain.sources.[N].weight
    integer    **Definition**
    Weight. A larger value indicates that content is pulled from this origin server more frequently. If there are multiple origin servers with the same priority, the weight determines the proportion of content pulled from each origin server.
    **Constraints**
    N/A
    **Range**
    1 to 100
    **Default Value**
    50
  domain.domain_origin_host.domain_id
    string    Domain name ID.
  domain.domain_origin_host.origin_host_type
    string    Host type. Possible values: **accelerate** (Select the acceleration domain name as the retrieval host domain name), **customize** (Use the user-defined domain name as the retrieval host domain name).
  domain.domain_origin_host.customize_domain
    string    Custom domain name of the retrieval host.
  domain.https_status
    integer    Specifies whether HTTPS acceleration is enabled.
    0: HTTPS acceleration is disabled.
    1: HTTPS acceleration is enabled and the protocol for content retrieval is same as the user request.
    2: HTTPS acceleration is enabled and the protocol for content retrieval is HTTP.
    3: HTTPS acceleration is enabled and the protocol for content retrieval is HTTP.
  domain.create_time
    integer    **Definition**
    Time when the domain name was created. The value is expressed as milliseconds since 00:00:00 UTC on 1 January 1970.
    **Constraints**
    N/A
    **Range**
    N/A
  domain.modify_time
    integer    **Definition**
    Time when the domain name was modified. The value is expressed as milliseconds since 00:00:00 UTC on 1 January 1970.
    **Constraints**
    N/A
    **Range**
    N/A
  domain.disabled
    integer    Specifies whether the domain is banned. Possible values: **0** (not banned) and **1** (banned).
  domain.locked
    integer    Specifies whether the domain is locked. Possible values: **0** (not locked) and **1** (locked).
  domain.auto_refresh_preheat
    integer    Specifies whether automatic refreshing and preheating are enabled. Possible values: **0** (disabled) and **1** (enabled).
  domain.service_area
    string    Specifies the CDN service area. Possible values: **mainland_china** (Chinese mainland), **outside_mainland_china** (outside the Chinese mainland), and **global** (global).
  domain.range_status
    string    Specifies whether range-based retrieval is enabled.Possible values: **off** (disabled) and **on** (enabled).
  domain.follow_status
    string    Specifies whether redirect retrieval is enabled.Possible values: **off** (disabled) and **on** (enabled).
  domain.origin_status
    string    Specifies whether content retrieval is disabled.Possible values: **off** (disabled) and **on** (enabled).
  domain.banned_reason
    string    Specifies the reason for disabling the domain name.
    1: This domain name is banned because it contains inappropriate content.
    2: This domain name is banned because its MIIT license has expired.
    3: This domain name is banned after being attacked.
    150: This domain name is banned because it contains pornographic content.
    151: This domain name is banned because it contains sensitive political content.
    152: This domain name is banned because it contains violent content.
    153: This domain name is banned because it contains gambling content.
  domain.locked_reason
    string    **Definition**
    Reason for locking the domain name.
    **Constraints**
    N/A
    **Range**
    N/A
  domain.enterprise_project_id
    string    **Definition**
    Enterprise project ID.
    You can obtain it by calling the ListEnterpriseProject API of EPS.
    **Constraints**
    N/A
    **Range**
    N/A
  domain.cnames
    string    **Definition**
    CNAME of the domain name. Multiple CNAMEs are separated with commas (,).
    **Constraints**
    N/A
    **Range**
    N/A
  domain.tags.[N].key
    string    Key of a Tag Management Service (TMS) resource tag.
  domain.tags.[N].value
    string    Value of the TMS resource tag.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domain": {
    "auto_refresh_preheat": 0,
    "business_type": "web",
    "cname": "www.example1.example2.0002.example3.com.c.example4.com",
    "create_time": 1532403213673,
    "disabled": 0,
    "domain_name": "www.example1.example2.0002.example3.com",
    "domain_origin_host": {
      "customize_domain": "www.example1.example2.0002.example3.com",
      "domain_id": "ff8080***********************722",
      "origin_host_type": "accelerate"
    },
    "domain_status": "configuring",
    "follow_status": "off",
    "https_status": 0,
    "id": "ff8080***********************722",
    "locked": 0,
    "modify_time": 1532403548714,
    "origin_status": "off",
    "range_status": "off",
    "service_area": "mainland_china",
    "sources": [
      {
        "active_standby": 1,
        "domain_id": "ff8080***********************722",
        "http_port": 80,
        "https_port": 443,
        "ip_or_domain": "1.2.3.4",
        "origin_type": "ipaddr"
      }
    ],
    "user_domain_id": "6e358***********************a441"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
