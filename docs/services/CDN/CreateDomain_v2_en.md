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
    required    string    body    Specifies the service type of the domain name. Possible values: **web** (static acceleration), **download** (download acceleration), **video** (streaming media acceleration), and **wholeSite** (whole site acceleration).
  --domain.domain_name
    required    string    body    **Definition**
    Domain name to be added to the CDN console for acceleration.
    > Adding a wildcard domain name automatically enables CDN acceleration for all associated secondary domain names.
    
    **Constraints**
    An acceleration domain name must be unique.
    **Range**
    - A domain name can contain up to 200 characters.
    - A domain name can contain only letters, digits, hyphens (-), and periods (.). It cannot start or end with a hyphen or period.
    - Wildcard characters (\*) are supported. A wildcard domain name must start with a wildcard character (\*).
    - Each domain name label (for example, xxx in xxx.xxx.com) can contain up to 63 characters.
    
    **Default Value**
    N/A
  --domain.sources.[N].active_standby
    required    integer    body    Whether the origin server is primary or standby. Possible values: **1** (primary) and **0** (standby).
  --domain.sources.[N].ip_or_domain
    required    string    body    Non-intranet IP address or domain name of the origin server.
  --domain.sources.[N].origin_type
    required    string    body    Origin server type. Possible values: **ipaddr** (origin server IP address), **domain** (origin server domain name), and **obs_bucket** (OBS bucket domain name).
  --domain.enterprise_project_id
    optional    string    body    Enterprise project to which an acceleration domain name is added. This parameter is valid only when the enterprise project function is enabled. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
  --domain.service_area
    optional    string    body    Specifies the scope of the CDN service. Possible values: **mainland_china** (Chinese mainland), **outside_mainland_china** (outside the Chinese mainland), and **global** (global).
  --domain.sources.[N].domain_id
    optional    string    body    Domain name ID.
  --domain.sources.[N].enable_obs_web_hosting
    optional    integer    body    Whether static website hosting is enabled for the OBS bucket. Possible values: **0** (disabled) and **1** (enabled). This parameter is passed only when **origin_type** is set to **obs_bucket**.
  --domain.sources.[N].http_port
    optional    integer    body    HTTP port. Default value: **80**. The port number ranges from 1 to 65535.
  --domain.sources.[N].https_port
    optional    integer    body    HTTPS port. Default value: **443**. The port number ranges from 1 to 65535.
  --domain.sources.[N].obs_bucket_type
    optional    string    body    OBS bucket type. This parameter is mandatory when the origin server type is OBS bucket. Default value: **public**.
      - **private**: private bucket (Users except those authorized by the bucket ACL do not have the permission to access the bucket.)
      - **public**: public bucket (Any user can read objects in the bucket.)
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
      "domain_name": "www.example2.com",
      "enterprise_project_id": "string",
      "service_area": "mainland_china",
      "sources": [
        {
          "active_standby": 1,
          "domain_id": "ab1234a*********************g56",
          "enable_obs_web_hosting": 0,
          "http_port": 0,
          "https_port": 0,
          "ip_or_domain": "10.62.53.75",
          "obs_bucket_type": "string",
          "origin_type": "ipaddr"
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
