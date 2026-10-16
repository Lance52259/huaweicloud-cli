# ShowRefer

This API is used to query a referer list.

- Service: CDN (CDN)
- API Version: v1
- Request: `GET /v1.0/cdn/domains/{{domain_id}}/referer`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Domain name ID.
  --enterprise_project_id
    optional    string    query    Enterprise project that the resource belongs to. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
```

## Examples

```bash
hcloud CDN ShowRefer/v1 --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  referer.referer_type
    integer    Specifies the type of the referer filtering rule. Possible values: **0** (no referer filtering), **1** (blacklist), and **2** (whitelist). Default value: **0**.
  referer.referer_list
    string    Specifies the referer validation configuration. Multiple IP addresses or domain names are supported and they must be separated by semicolons (;). This parameter is mandatory when referer validation is enabled.
  referer.include_empty
    boolean    Specifies whether a blank referer is included in the blacklist or whitelist. If you configure a referer blacklist and enable this function, requests with no referers are not allowed. If you configure a referer whitelist and enable this function, requests with no referers are allowed. By default, blank referers are not included.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "referer": {
    "include_empty": false,
    "referer_list": "www.example1.com;www.example2.com",
    "referer_type": 1
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
