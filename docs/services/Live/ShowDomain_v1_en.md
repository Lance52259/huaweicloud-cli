# ShowDomain

This API is used to query a domain name.

- Service: Live (Live)
- API Version: v1
- Request: `GET /v1/{{project_id}}/domain`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain
    optional    string    query    Domain name. If this parameter is not specified, all domain names under your account are returned.
  --enterprise_project_id
    optional    string    query    Enterprise project ID. If this parameter is not set, information about all domain names is returned.
```

## Examples

```bash
hcloud Live ShowDomain/v1 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    number    Total number of records in the query result.
  domain_info.[N].domain
    string    Domain name.
  domain_info.[N].domain_type
    string    Domain name type.
  domain_info.[N].vendor
    string    CDN vendor.
  domain_info.[N].region
    string    Live center to which a live streaming channel belongs.
  domain_info.[N].domain_cname
    string    CNAME record of the domain name.
  domain_info.[N].status
    string    Status of the domain name.
  domain_info.[N].related_domain
    string    Ingest domain name associated with the streaming domain name. This parameter is valid only when **domain_type** is set to **pull**.
  domain_info.[N].create_time
    string    Time when the domain name was created. The value is in the format of yyyy-mm-ddThh:mm:ssZ (UTC time).
  domain_info.[N].status_describe
    string    Status description.
  domain_info.[N].service_area
    string    Domain name application region
    - mainland_china: applicable in the Chinese mainland
    - outside_mainland_china: applicable outside the Chinese mainland
    - global: applicable in the Global acceleration
  domain_info.[N].enterprise_project_id
    string    Enterprise project ID.
  domain_info.[N].pull_protocol
    string    Stream pull protocol supported by the domain name. This parameter is valid only when **domain_type** is set to **pull**.
    If this parameter is not specified, FLV and RTMP are supported by default.
    - flv_rtmp: FLV and RTMP
    - hls: HLS
  domain_info.[N].is_ipv6
    boolean    Indicates whether the IPv6 function is enabled. The default value is disabled. The value true indicates that the IPv6 function is enabled. false or empty indicates that the function is disabled.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domain_info": [
    {
      "create_time": "2020-01-19T02:57:00Z",
      "domain": "play.example.huawei.com",
      "domain_cname": "play.example.huawei.com.c.cdnhwc3.com",
      "domain_type": "pull",
      "region": "cn-north-1",
      "related_domain": "publish.example.huawei.com",
      "status": "on",
      "vendor": "uCDN"
    },
    {
      "create_time": "2020-01-19T02:58:00Z",
      "domain": "publish.example.huawei.com",
      "domain_cname": "publish.example.huawei.com.c.cdnhwc3.com",
      "domain_type": "push",
      "region": "cn-north-1",
      "related_domain": "",
      "status": "on",
      "vendor": "uCDN"
    }
  ],
  "total": 2
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "LIVE.103011019",
  "error_msg": "Request Illegal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
