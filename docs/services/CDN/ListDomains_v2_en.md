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
    "business_type": "string",
    "domain_name": "string",
    "domain_status": "string",
    "enterprise_project_id": "0",
    "exact_match": true,
    "page_number": 1,
    "page_size": 10,
    "service_area": "string",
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
  total
    integer    Total number of records.
  domains.[N].id
    string    **Definition**
    Domain name ID.
    **Constraints**
    N/A
    **Range**
    N/A
  domains.[N].domain_name
    string    **Definition**
    Domain name.
    **Constraints**
    N/A
    **Range**
    N/A
  domains.[N].business_type
    string    Service type of the domain name. Possible values: **web** (website acceleration), **download** (file download acceleration), **video** (on-demand service acceleration), and **wholeSite** (whole site acceleration).
  domains.[N].domain_status
    string    Domain name status. Possible values:
    - **online**: CDN has been enabled for this domain name.
    - **offline**: CDN has been disabled for this domain name.
    - **configuring**: The domain name configuration is in progress.
    - **configure_failed**: The configuration fails.
    - **configure_failed**: The configuration fails.
    - **check_failed**: The domain name fails the review.
    - **deleting**: The domain name is being deleted.
  domains.[N].cname
    string    **Definition**
    CNAME of the domain name.
    **Constraints**
    N/A
    **Range**
    N/A
  domains.[N].sources.[N].domain_id
    string    Domain name ID.
  domains.[N].sources.[N].ip_or_domain
    string    Non-intranet IP address or domain name of the origin server.
  domains.[N].sources.[N].origin_type
    string    Origin server type. Possible values: **ipaddr** (origin server IP address), **domain** (origin server domain name), and **obs_bucket** (OBS bucket domain name).
  domains.[N].sources.[N].obs_bucket_type
    string    OBS bucket type.
      - **private**: private bucket (Users except those authorized by the bucket ACL do not have the permission to access the bucket.)
      - **public**: public bucket (Any user can read objects in the bucket.)
  domains.[N].sources.[N].active_standby
    integer    Whether the origin server is primary or standby. Possible values: **1** (primary) and **0** (standby).
  domains.[N].sources.[N].enable_obs_web_hosting
    integer    Whether static hosting is enabled for an OBS bucket. Possible values: **0** (disabled) and **1** (enabled). This parameter is passed only when **origin_type** is set to **obs_bucket**.
  domains.[N].domain_origin_host
    string    Host header settings for origin pull.
  domains.[N].domain_origin_host.domain_id
    string    Domain name ID.
  domains.[N].domain_origin_host.origin_host_type
    string    Host type. Possible values: **accelerate** (Select the acceleration domain name as the retrieval host domain name), **customize** (Use the user-defined domain name as the retrieval host domain name).
  domains.[N].domain_origin_host.customize_domain
    string    Custom domain name of the retrieval host.
  domains.[N].https_status
    integer    Whether HTTPS is enabled for acceleration. Possible values:
    - **0**: disabled
    - **1**: enabled
  domains.[N].create_time
    integer    **Definition**
    Time when the domain name was created. The value is expressed as milliseconds since 00:00:00 UTC on 1 January 1970.
    **Constraints**
    N/A
    **Range**
    N/A
  domains.[N].modify_time
    integer    **Definition**
    Time when the domain name was modified. The value is expressed as milliseconds since 00:00:00 UTC on 1 January 1970.
    **Constraints**
    N/A
    **Range**
    N/A
  domains.[N].disabled
    integer    Whether the domain name is banned. Possible values: **0** (not banned) and **1** (banned).
  domains.[N].locked
    integer    Whether the domain name is locked. Possible values: **0** (not locked) and **1** (locked).
  domains.[N].auto_refresh_preheat
    integer    Whether automatic cache purge and prefetch are enabled. Possible values: **0** (disabled) and **1** (enabled).
  domains.[N].service_area
    string    Service area of the CDN service. Possible values: **mainland_china** (Chinese mainland), **outside_mainland_china** (outside the Chinese mainland), and **global** (global).
  domains.[N].range_status
    string    Whether range requests are supported. Possible values:
    - **on**: supported
    - **off**: not supported
  domains.[N].follow_status
    string    Whether redirect from origin is enabled. Possible values:
    - **on**: enabled
    - **off**: disabled
  domains.[N].origin_status
    string    Origin pull status. Possible values:
    - **on**: enabled
    - **off**: disabled
  domains.[N].banned_reason
    string    **Definition**
    Reason for banning the domain name.
    **Constraints**
    N/A
    **Range**
    N/A
  domains.[N].locked_reason
    string    **Definition**
    Reason for locking the domain name.
    **Constraints**
    N/A
    **Range**
    N/A
  domains.[N].enterprise_project_id
    string    **Definition**
    Enterprise project ID.
    You can obtain it by calling the ListEnterpriseProject API of EPS.
    **Constraints**
    N/A
    **Range**
    N/A
  domains.[N].tags.[N].key
    string    Key of a Tag Management Service (TMS) resource tag.
  domains.[N].tags.[N].value
    string    Value of the TMS resource tag.
  domains.[N].origin_protocol
    string    **Definition**
    Request protocol for CDN origin pull.
    **Constraints**
    N/A
    **Range**
    - **follow**: same as user
    - **http**: HTTP
    - **https**: HTTPS
    
    **Default Value**
    http
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domains": [
    "string"
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
