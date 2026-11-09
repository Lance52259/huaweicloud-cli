# UpdateDomainOrigin

This API is used to modify the origin server settings of a domain name.

- Service: CDN (CDN)
- API Version: v1
- Request: `PUT /v1.0/cdn/domains/{{domain_id}}/origin`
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
  --origin.sources.[N].active_standby
    required    integer    body    Specifies whether the origin server is active or standby. Possible values: **1** (active) and **0** (standby). An active origin server is mandatory, whereas a standby origin server is optional.
  --origin.sources.[N].ip_or_domain
    required    string    body    Specifies the IP address or domain name of the origin server.
  --origin.sources.[N].origin_type
    required    string    body    Origin server type, which can be origin server IP address, origin server domain name, and OBS bucket domain name.
  --origin.sources.[N].domain_id
    optional    string    body    Domain name ID.
  --origin.sources.[N].enable_obs_web_hosting
    optional    integer    body    Specifies whether static hosting is enabled for an OBS bucket. Possible values: **0** (disabled) and **1** (enabled). This parameter is passed only when **origin_type** is set to **obs_bucket**.
  --origin.sources.[N].http_port
    optional    integer    body    Specifies the HTTP port. Default value: **80**.
  --origin.sources.[N].https_port
    optional    integer    body    Specifies the HTTPS port. Default value: **443**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN UpdateDomainOrigin/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN UpdateDomainOrigin/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "origin": {
      "sources": [
        {
          "active_standby": 0,
          "domain_id": "ab1234a*********************g56",
          "enable_obs_web_hosting": 0,
          "http_port": 0,
          "https_port": 0,
          "ip_or_domain": "string",
          "origin_type": "ipaddr"
        }
      ]
    }
  },
  "path": {
    "domain_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN UpdateDomainOrigin/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  origin.sources.[N].domain_id
    string    Domain name ID.
  origin.sources.[N].ip_or_domain
    string    Specifies the IP address or domain name of the origin server.
  origin.sources.[N].origin_type
    string    Origin server type, which can be origin server IP address, origin server domain name, and OBS bucket domain name.
  origin.sources.[N].active_standby
    integer    Specifies whether the origin server is active or standby. Possible values: **1** (active) and **0** (standby). An active origin server is mandatory, whereas a standby origin server is optional.
  origin.sources.[N].enable_obs_web_hosting
    integer    Specifies whether static hosting is enabled for an OBS bucket. Possible values: **0** (disabled) and **1** (enabled). This parameter is passed only when **origin_type** is set to **obs_bucket**.
  origin.sources.[N].http_port
    integer    Specifies the HTTP port. Default value: **80**.
  origin.sources.[N].https_port
    integer    Specifies the HTTPS port. Default value: **443**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "origin": {
    "sources": [
      {
        "active_standby": 1,
        "domain_id": "12ab***********************02b71",
        "http_port": 80,
        "https_port": 443,
        "ip_or_domain": "1.2.3.4",
        "origin_type": "ipaddr"
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
