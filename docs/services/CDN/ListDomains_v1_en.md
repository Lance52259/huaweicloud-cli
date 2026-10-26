# ListDomains

This API is used to query accelerated domain names.

- Service: CDN (CDN)
- API Version: v1
- Request: `GET /v1.0/cdn/domains`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --business_type
    optional    string    query    Specifies the service type of the accelerated domain name. Possible values:
     - **web** (image and small file delivery acceleration)
     - **download** (large file download acceleration)
     - **video** (on-demand audio and video acceleration)
     - **wholeSite** (whole site acceleration)
  --domain_name
    optional    string    query    Specifies the accelerated domain name, which is matched in a fuzzy manner. The value contains 1 to 255 characters.
  --domain_status
    optional    string    query    Specifies the status of the accelerated domain name. Possible values:
     - **online**: CDN has been enabled for this domain name.
     - **offline**: CDN has been disabled for this domain name.
     - **configuring**: The domain name configuration is in progress.
     - **configure_failed**: The configuration fails.
     - **checking**: The domain is being reviewed.
     - **check_failed**: The domain fails the review.
     - **deleting**: The domain name is being deleted.
  --enterprise_project_id
    optional    string    query    Enterprise project that the resource belongs to. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
  --exact_match
    optional    boolean    query    Exact match. **true**: enabled; **false**: disabled.
  --page_number
    optional    integer    query    Number of the page to be queried, that is, the page from which the query starts. The value ranges from 1 to 65,535. The default value is **1**.
  --page_size
    optional    integer    query    Number of domain names on each page. The value ranges from 1 to 10,000. The default value is **30**.
  --service_area
    optional    string    query    Specifies the area covered by the acceleration service. Possible values:
     - **mainland_china**: Chinese mainland.
     - **outside_mainland_china**: outside the Chinese mainland.
     - **global**: global.
  --show_tags
    optional    boolean    query    Whether to display tags. **true**: displayed; **false**: not displayed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN ListDomains/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ListDomains/v1 --skeleton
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
hcloud CDN ListDomains/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Specifies the total number of records.
  domains.[N].id
    string    Specifies the accelerated domain name ID.
  domains.[N].domain_name
    string    Specifies the accelerated domain name.
  domains.[N].business_type
    string    Specifies the service type of the domain name. Possible values: **web** (static acceleration), **download** (download acceleration), **video** (streaming media acceleration), and **wholeSite** (whole site acceleration).
  domains.[N].user_domain_id
    string    Specifies the domain ID of the domain name's owner.
  domains.[N].domain_status
    string    Specifies the status of the accelerated domain name. Possible values: **online** (CDN enabled), **offline** (CDN disabled), **configuring** (being configured) **configure_failed** (configuration failed), **checking** (being reviewed), **check_failed** (rejected after review), and **deleting** (being deleted).
  domains.[N].cname
    string    Specifies the CNAME record of the accelerated domain name.
  domains.[N].sources.[N].domain_id
    string    Domain name ID.
  domains.[N].sources.[N].ip_or_domain
    string    Specifies the IP address or domain name of the origin server.
  domains.[N].sources.[N].origin_type
    string    Origin server type. Possible values: **ipaddr** (origin server IP address), **domain** (origin server domain name), and **obs_bucket** (OBS bucket domain name). If the origin server type is **ipaddr**, only IPv4 addresses are supported. If there are multiple IP addresses, you must specify multiple objects to pass these addresses respectively, and the values of the parameters except the IP address in these objects must be the same. Specify up to 50 IP addresses for the primary or standby origin server. If the origin server type is **domain**, only one domain name is supported. The address type can be either IP address or domain name.
  domains.[N].sources.[N].active_standby
    integer    Whether the origin server is primary or standby. Possible values: **1** (primary) and **0** (standby).
  domains.[N].sources.[N].enable_obs_web_hosting
    integer    Specifies whether static hosting is enabled for an OBS bucket. Possible values: **0** (disabled) and **1** (enabled). This parameter is passed only when **origin_type** is set to **obs_bucket**.
  domains.[N].domain_origin_host.domain_id
    string    Specifies the domain name ID. For details, see *Querying Details About a Domain Name*.
  domains.[N].domain_origin_host.origin_host_type
    string    Host type. Possible values: **accelerate** (Select the acceleration domain name as the retrieval host domain name), **customize** (Use the user-defined domain name as the retrieval host domain name).
  domains.[N].domain_origin_host.customize_domain
    string    Specifies the custom domain name of the retrieval host.
  domains.[N].https_status
    integer    Specifies whether HTTPS acceleration is enabled.
  domains.[N].create_time
    integer    Specifies the time when the domain name was created. The value is the number of milliseconds since the UNIX epoch (Jan 1, 1970).
  domains.[N].modify_time
    integer    Specifies the time when the domain name was modified. The value is the number of milliseconds since the UNIX epoch (Jan 1, 1970).
  domains.[N].disabled
    integer    Specifies whether the domain is banned. Possible values: **0** (not banned) and **1** (banned).
  domains.[N].locked
    integer    Specifies whether the domain is locked. Possible values: **0** (not locked) and **1** (locked).
  domains.[N].auto_refresh_preheat
    integer    Specifies whether automatic refreshing and preheating are enabled. Possible values: **0** (disabled) and **1** (enabled).
  domains.[N].service_area
    string    Specifies the scope of the CDN service. Possible values: **mainland_china** (Chinese mainland), **outside_mainland_china** (outside the Chinese mainland), and **global** (global).
  domains.[N].range_status
    string    Specifies whether range-based retrieval is enabled.
  domains.[N].follow_status
    string    Specifies whether redirect retrieval is enabled.
  domains.[N].origin_status
    string    Specifies whether content retrieval is disabled.
  domains.[N].banned_reason
    string    Specifies the reason for disabling the domain name.
  domains.[N].locked_reason
    string    Specifies the reason for locking the domain name.
  domains.[N].enterprise_project_id
    string    ID of the enterprise project to which the resource belongs. This parameter is valid only when the enterprise project function is enabled. If this parameter is not specified, the default project is queried. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
  domains.[N].tags.[N].key
    string    Key of a Tag Management Service (TMS) resource tag. A key contains up to 36 Unicode characters. This parameter cannot be left blank. It cannot contain non-printable ASCII characters (0–31).
  domains.[N].tags.[N].value
    string    Value of the TMS resource tag. A value contains up to 43 Unicode characters and can be empty. For tag deletion, if **value** is specified, the tag key and value are deleted. If **value** is not specified, the tag key is deleted.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domains": [
    {
      "auto_refresh_preheat": 0,
      "business_type": "web",
      "cname": "www.example.com.c.test.com",
      "create_time": 1516861994806,
      "disabled": 0,
      "domain_name": "www.example.com",
      "domain_origin_host": {
        "customize_domain": "www.xxxx.com",
        "domain_id": "ab1234a*********************g56",
        "origin_host_type": "customize"
      },
      "domain_status": "online",
      "follow_status": "off",
      "https_status": 0,
      "id": "ab1234a*********************g56",
      "locked": 0,
      "modify_time": 1532405346365,
      "origin_status": "on",
      "range_status": "off",
      "service_area": "mainland_china",
      "sources": [
        {
          "active_standby": 1,
          "ip_or_domain": "1.2.3.4",
          "origin_type": "ipaddr"
        }
      ],
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "user_domain_id": "1e234********************441"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
