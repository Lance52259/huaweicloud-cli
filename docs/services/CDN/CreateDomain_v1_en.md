# CreateDomain

This API is used to create a domain name.

- Service: CDN (CDN)
- API Version: v1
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
    required    string    body    Domain name. The domain name consists of one or more parts, representing domains at different levels. These parts, technically known as labels, are concatenated and delimited by periods (.). A label consists of case-insensitive letters, numbers, and hyphens (-). The domain name can contain up to 75 characters. Do not start or end a domain name with hyphens (-).
  --domain.sources.[N].active_standby
    required    integer    body    Whether the origin server is primary or standby. Possible values: **1** (primary) and **0** (standby).
  --domain.sources.[N].ip_or_domain
    required    string    body    Specifies the IP address or domain name of the origin server.
  --domain.sources.[N].origin_type
    required    string    body    Origin server type. Possible values: **ipaddr** (origin server IP address), **domain** (origin server domain name), and **obs_bucket** (OBS bucket domain name). If the origin server type is **ipaddr**, only IPv4 addresses are supported. If there are multiple IP addresses, you must specify multiple objects to pass these addresses respectively, and the values of the parameters except the IP address in these objects must be the same. Specify up to 50 IP addresses for the primary or standby origin server. If the origin server type is **domain**, only one domain name is supported. The address type can be either IP address or domain name.
  --domain.enterprise_project_id
    optional    string    body    Enterprise project to which an acceleration domain name is added. This parameter is valid only when the enterprise project function is enabled. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
  --domain.service_area
    optional    string    body    Specifies the scope of the CDN service. Possible values: **mainland_china** (Chinese mainland), **outside_mainland_china** (outside the Chinese mainland), and **global** (global).
  --domain.sources.[N].domain_id
    optional    string    body    Domain name ID.
  --domain.sources.[N].enable_obs_web_hosting
    optional    integer    body    Specifies whether static hosting is enabled for an OBS bucket. Possible values: **0** (disabled) and **1** (enabled). This parameter is passed only when **origin_type** is set to **obs_bucket**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN CreateDomain/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN CreateDomain/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "domain": {
      "business_type": "web",
      "domain_name": "string",
      "enterprise_project_id": "string",
      "service_area": "mainland_china",
      "sources": [
        {
          "active_standby": 1,
          "domain_id": "ab1234a*********************g56",
          "enable_obs_web_hosting": 0,
          "ip_or_domain": "10.62.53.75",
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
hcloud CDN CreateDomain/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
    string    Specifies the IP address or domain name of the origin server.
  domain.sources.[N].origin_type
    string    Origin server type. Possible values: **ipaddr** (origin server IP address), **domain** (origin server domain name), and **obs_bucket** (OBS bucket domain name). If the origin server type is **ipaddr**, only IPv4 addresses are supported. If there are multiple IP addresses, you must specify multiple objects to pass these addresses respectively, and the values of the parameters except the IP address in these objects must be the same. Specify up to 50 IP addresses for the primary or standby origin server. If the origin server type is **domain**, only one domain name is supported. The address type can be either IP address or domain name.
  domain.sources.[N].active_standby
    integer    Whether the origin server is primary or standby. Possible values: **1** (primary) and **0** (standby).
  domain.sources.[N].enable_obs_web_hosting
    integer    Specifies whether static hosting is enabled for an OBS bucket. Possible values: **0** (disabled) and **1** (enabled). This parameter is passed only when **origin_type** is set to **obs_bucket**.
  domain.domain_origin_host.domain_id
    string    Specifies the domain name ID. For details, see *Querying Details About a Domain Name*.
  domain.domain_origin_host.origin_host_type
    string    Host type. Possible values: **accelerate** (Select the acceleration domain name as the retrieval host domain name), **customize** (Use the user-defined domain name as the retrieval host domain name).
  domain.domain_origin_host.customize_domain
    string    Specifies the custom domain name of the retrieval host.
  domain.https_status
    integer    Specifies whether HTTPS acceleration is enabled.
  domain.create_time
    integer    Specifies the time when the domain name was created. The value is the number of milliseconds since the UNIX epoch (Jan 1, 1970).
  domain.modify_time
    integer    Specifies the time when the domain name was modified. The value is the number of milliseconds since the UNIX epoch (Jan 1, 1970).
  domain.disabled
    integer    Specifies whether the domain is banned. Possible values: **0** (not banned) and **1** (banned).
  domain.locked
    integer    Specifies whether the domain is locked. Possible values: **0** (not locked) and **1** (locked).
  domain.range_status
    string    Whether range requests are enabled. Possible values: **off** (disabled) and **on** (enabled).
  domain.follow_status
    string    Status of 302 redirect. Possible values: **off** (disabled) and **on** (enabled).
  domain.origin_status
    string    Specifies whether content retrieval is disabled.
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
