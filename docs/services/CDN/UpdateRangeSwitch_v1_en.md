# UpdateRangeSwitch

In range-based retrieval, the origin server sends data of a specified range to a CDN node based on the range information in the HTTP request header.

 Before enabling range-based retrieval, check whether the origin server supports range requests. If the origin server does not support range requests, enabling range-based retrieval will cause cache failure.


- Service: CDN (CDN)
- API Version: v1
- Request: `PUT /v1.0/cdn/domains/{{domain_id}}/range-switch`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Domain name ID.
  --enterprise_project_id
    optional    string    query    Enterprise project that the domain name to be modified belongs to. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
  --range_status
    required    string    body    Specifies the status of range-based retrieval. Possible values: **off** and **on**.
```

## Examples

```bash
hcloud CDN UpdateRangeSwitch/v1 --cli-profile=profileName --domain_id=value --range_status=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  origin_range.range_status
    string    Specifies the status of range-based retrieval. Possible values: **off** and **on**.
  origin_range.domain_id
    string    Domain name ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "origin_range": {
    "domain_id": "ff8080826812caa9016812dbfcd400ea",
    "range_status": "off"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
