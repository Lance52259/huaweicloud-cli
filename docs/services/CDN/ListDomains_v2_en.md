# ListDomains

This API is used to query domain names.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/domains`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --business_type
    optional    string    query    Service type of the domain name. Possible values:
    - **web** (website acceleration)
    - **download** (file download acceleration)
    - **video** (on-demand service acceleration)
    - **wholeSite** (whole site acceleration)
  --domain_name
    optional    string    query    Acceleration domain name, which is matched in a fuzzy manner. The value contains 1 to 255 characters.
  --domain_status
    optional    string    query    Domain name status. Possible values:
    - **online**: CDN has been enabled for this domain name.
    - **offline**: CDN has been disabled for this domain name.
    - **configuring**: The domain name configuration is in progress.
    - **configure_failed**: The configuration fails.
    - **checking**: The domain is being reviewed.
    - **check_failed**: The domain name fails the review.
    - **deleting**: The domain name is being deleted.
  --enterprise_project_id
    optional    string    query    ID of the enterprise project to which the resource belongs. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
  --exact_match
    optional    boolean    query    Exact match. **true**: enabled; **false**: disabled.
  --page_number
    optional    integer    query    Number of the page to be queried, that is, the page from which the query starts. The value ranges from 1 to 65,535. The default value is **1**.
  --page_size
    optional    integer    query    Number of domain names on each page. The value ranges from 1 to 10,000. The default value is **30**.
  --service_area
    optional    string    query    Area covered by the acceleration service. Possible values:
    - **mainland_china**: Chinese mainland.
    - **outside_mainland_china**: outside the Chinese mainland.
    - **global**: global.
  --show_tags
    optional    boolean    query    Whether to display tags. **true**: displayed; **false**: not displayed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN ListDomains/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ListDomains/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "business_type": "value",
    "domain_name": "value",
    "domain_status": "value",
    "enterprise_project_id": "value",
    "exact_match": true,
    "page_number": 1,
    "page_size": 1,
    "service_area": "value",
    "show_tags": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN ListDomains/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  domains
    array    Domain name details.
  domains.auto_refresh_preheat
    integer    Whether automatic cache purge and prefetch are enabled. Possible values: **0** (disabled) and **1** (enabled).
  domains.banned_reason
    string    Reason for disabling the domain name.
  domains.business_type
    string    Service type of the domain name. Possible values: **web** (website acceleration), **download** (file download acceleration), **video** (on-demand service acceleration), and **wholeSite** (whole site acceleration).
  domains.cname
    string    CNAME record of the domain name.
  domains.create_time
    integer    Time when the domain name was created. The value is the number of milliseconds since the UNIX epoch (Jan 01, 1970).
  domains.disabled
    integer    Whether the domain name is banned. Possible values: **0** (not banned) and **1** (banned).
  domains.domain_name
    string    Domain name.
  domains.domain_origin_host
    string    -
  domains.domain_origin_host.customize_domain
    string    Custom domain name of the retrieval host.
  domains.domain_origin_host.domain_id
    string    Domain name ID.
  domains.domain_origin_host.origin_host_type
    string    Host type. Possible values: **accelerate** (Select the acceleration domain name as the retrieval host domain name), **customize** (Use the user-defined domain name as the retrieval host domain name).
  domains.domain_status
    string    Domain name status. Possible values:
    - **online**: CDN has been enabled for this domain name.
    - **offline**: CDN has been disabled for this domain name.
    - **configuring**: The domain name configuration is in progress.
    - **configure_failed**: The configuration fails.
    - **configure_failed**: The configuration fails.
    - **check_failed**: The domain name fails the review.
    - **deleting**: The domain name is being deleted.
  domains.enterprise_project_id
    string    ID of the enterprise project to which the resource belongs. This parameter is valid only when the enterprise project function is enabled. If this parameter is not specified, the default project is queried. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
  domains.follow_status
    string    Whether redirect from origin is enabled. Possible values:
    - **on**: enabled
    - **off**: disabled
  domains.https_status
    integer    Whether HTTPS is enabled for acceleration. Possible values:
    - **0**: disabled
    - **1**: enabled
  domains.id
    string    Domain name ID.
  domains.locked
    integer    Whether the domain name is locked. Possible values: **0** (not locked) and **1** (locked).
  domains.locked_reason
    string    Reason for locking the domain name.
  domains.modify_time
    integer    Time when the domain name was modified. The value is the number of milliseconds since the UNIX epoch (Jan 01, 1970).
  domains.origin_status
    string    Origin pull status. Possible values:
    - **on**: enabled
    - **off**: disabled
  domains.range_status
    string    Whether range requests are supported. Possible values:
    - **on**: supported
    - **off**: not supported
  domains.service_area
    string    Service area of the CDN service. Possible values: **mainland_china** (Chinese mainland), **outside_mainland_china** (outside the Chinese mainland), and **global** (global).
  domains.sources
    array    Origin server address. The address type can be IP address or domain name. If the origin server address type is IP address, only IPv4 addresses are supported. If there are multiple IP addresses, you must specify multiple objects to pass these addresses respectively, and the values of the parameters except the IP address in these objects must be the same. Specify up to 15 IP addresses for the primary or standby origin server. If the origin server address type is domain name, only one domain name is supported. The address type can be either IP address or domain name.
  domains.sources.active_standby
    integer    Whether the origin server is primary or standby. Possible values: **1** (primary) and **0** (standby).
  domains.sources.domain_id
    string    Domain name ID.
  domains.sources.enable_obs_web_hosting
    integer    Whether static hosting is enabled for an OBS bucket. Possible values: **0** (disabled) and **1** (enabled). This parameter is passed only when **origin_type** is set to **obs_bucket**.
  domains.sources.ip_or_domain
    string    Non-intranet IP address or domain name of the origin server.
  domains.sources.obs_bucket_type
    string    OBS bucket type.
      - **private**: private bucket (Users except those authorized by the bucket ACL do not have the permission to access the bucket.)
      - **public**: public bucket (Any user can read objects in the bucket.)
  domains.sources.origin_type
    string    Origin server type. Possible values: **ipaddr** (origin server IP address), **domain** (origin server domain name), and **obs_bucket** (OBS bucket domain name).
  domains.tags
    array    Tag information.
  domains.tags.key
    string    Key of a Tag Management Service (TMS) resource tag.
  domains.tags.value
    string    Value of the TMS resource tag.
  total
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domains": [
    {
      "auto_refresh_preheat": 0,
      "banned_reason": 152,
      "business_type": "web",
      "cname": "www.example.com.c.test.com",
      "create_time": 1516861994806,
      "disabled": 0,
      "domain_name": "example1.example2.example3.com",
      "domain_origin_host": {
        "customize_domain": "customize",
        "domain_id": "ab1234a*********************g56",
        "origin_host_type": "www.xxxx.com"
      },
      "domain_status": "online",
      "enterprise_project_id": "string",
      "follow_status": "off",
      "https_status": 0,
      "id": "ab1234a*********************g56",
      "locked": 0,
      "locked_reason": "The domain name has special configurations and has been locked. Submit a service ticket if you want to perform operations on it.",
      "modify_time": 1532405346365,
      "origin_status": "off",
      "range_status": "off",
      "service_area": "mainland_china",
      "sources": [
        {
          "active_standby": 1,
          "domain_id": "ab1234a*********************g56",
          "enable_obs_web_hosting": 0,
          "ip_or_domain": "10.62.53.75",
          "obs_bucket_type": "string",
          "origin_type": "ipaddr"
        }
      ],
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ]
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error": {
    "error_code": "CDN.0001",
    "error_msg": "Parameter error."
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
