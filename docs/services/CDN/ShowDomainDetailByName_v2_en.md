# ShowDomainDetailByName

This API is used to query details about a domain name.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/configuration/domains/{{domain_name}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_name
    required    string    path    Domain name.
  --enterprise_project_id
    optional    string    query    ID of the enterprise project to which the resource belongs. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
```

## Examples

```bash
hcloud CDN ShowDomainDetailByName/v2 --cli-profile=profileName --domain_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  domain
    string    -
  domain.business_type
    string    Service type of the domain name. Possible values: **web** (website acceleration), **download** (file download acceleration), **video** (on-demand service acceleration), and **wholeSite** (whole site acceleration).
  domain.cname
    string    CNAME record of the domain name.
  domain.create_time
    integer    Time when the domain name was created. The value is the number of milliseconds since the UNIX epoch (Jan 01, 1970).
  domain.disabled
    integer    Whether the domain name is banned. Possible values: **0** (not banned) and **1** (banned).
  domain.domain_name
    string    Domain name.
  domain.domain_status
    string    Domain name status. Possible values:
    - **online**: CDN has been enabled for this domain name.
    - **offline**: CDN has been disabled for this domain name.
    - **configuring**: The domain name configuration is in progress.
    - **configure_failed**: The configuration fails.
    - **configure_failed**: The configuration fails.
    - **check_failed**: The domain name fails the review.
    - **deleting**: The domain name is being deleted.
  domain.https_status
    integer    Whether HTTPS is enabled for acceleration.
    **0**: HTTPS is disabled.
    **1**: HTTPS is enabled and the protocol for content retrieval is same as the user request.
    **2**: HTTPS is enabled and the protocol for content retrieval is HTTP.
    **3**: HTTPS is enabled and the protocol for content retrieval is HTTPS.
  domain.id
    string    Domain name ID.
  domain.locked
    integer    Whether the domain name is locked. Possible values: **0** (not locked) and **1** (locked).
  domain.service_area
    string    Service area of the CDN service. Possible values: **mainland_china** (Chinese mainland), **outside_mainland_china** (outside the Chinese mainland), and **global** (global).
  domain.sources
    array    Origin server address. The address type can be IP address or domain name. If the origin server address type is IP address, only IPv4 addresses are supported. If there are multiple IP addresses, you must specify multiple objects to pass these addresses respectively, and the values of the parameters except the IP address in these objects must be the same. Specify up to 15 IP addresses for the primary or standby origin server. If the origin server address type is domain name, only one domain name is supported. The address type can be either IP address or domain name.
  domain.sources.host_name
    string    Retrieval host. The default value is the acceleration domain name.
  domain.sources.http_port
    integer    HTTP port. Default value: **80**. The port number ranges from 1 to 65535.
  domain.sources.https_port
    integer    HTTPS port. Default value: **443**. The port number ranges from 1 to 65535.
  domain.sources.obs_bucket_type
    string    OBS bucket type.
      - **private**: private bucket (Users except those authorized by the bucket ACL do not have the permission to access the bucket.)
      - **public**: public bucket (Any user can read objects in the bucket.)
  domain.sources.obs_web_hosting_status
    string    Whether to enable static website hosting for the OBS bucket. This parameter is mandatory when the origin server type is **obs_bucket**. Possible values: **off** (disabled) and **on** (enabled).
  domain.sources.origin_addr
    string    IP address or domain name of the origin server.
  domain.sources.origin_type
    string    Origin server type.
    Possible values: **ipaddr** (IP address), **domain** (domain name), and **obs_bucket** (OBS bucket).
  domain.sources.priority
    integer    Origin server priority. Possible values: **70** (primary) and **30** (standby).
  domain.update_time
    integer    Time when the domain name was modified. The value is the number of milliseconds since the UNIX epoch (Jan 01, 1970).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domain": {
    "business_type": "web",
    "cname": "www.example.com.c.test.com",
    "create_time": 1516861994806,
    "disabled": 0,
    "domain_name": "string",
    "domain_status": "online",
    "https_status": 0,
    "id": "ab1234a*********************g56",
    "locked": 0,
    "service_area": "mainland_china",
    "sources": [
      {
        "host_name": "string",
        "http_port": 0,
        "https_port": 0,
        "obs_bucket_type": "string",
        "obs_web_hosting_status": "string",
        "origin_addr": "192.168.1.1",
        "origin_type": "ipaddr",
        "priority": 70
      }
    ],
    "update_time": 1532405346365
  }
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
