# UpdateDomain

This API is used to modify details about a streaming domain name or an ingest domain name.

- Service: Live (Live)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/domain`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain
    required    string    body    Domain name, which cannot be changed.
  --enterprise_project_id
    optional    string    body    Enterprise project ID.
  --status
    optional    string    body    Status of the domain name. You can modify this parameter to enable or disable the domain name. You cannot enable or disable a domain name that is being configured.
```

## Examples

```bash
hcloud Live UpdateDomain/v1 --cli-profile=profileName --project_id=value --domain=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  domain
    string    Domain name.
  domain_type
    string    Domain type
    - pull: streaming domain name
    - push: ingest domain name
  domain_cname
    string    CNAME record of the domain name.
  region
    string    Live center to which a live streaming channel belongs.
  status
    string    Status of the domain name.
  create_time
    string    Time when the domain name was created. The value is in the format of yyyy-mm-ddThh:mm:ssZ (UTC time).
  status_describe
    string    Status description.
  service_area
    string    Domain name application region
    - mainland_china: applicable in the Chinese mainland
    - outside_mainland_china: applicable outside the Chinese mainland
    - global: applicable in the Global acceleration
  enterprise_project_id
    string    Enterprise project ID.
  pull_protocol
    string    Stream pull protocol supported by the domain name. This parameter is valid only when **domain_type** is set to **pull**.
    If this parameter is not specified, FLV and RTMP are supported by default.
    - flv_rtmp: FLV and RTMP
    - hls: HLS
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2020-01-19T02:57:00Z",
  "domain": "play.example.huawei.com",
  "domain_cname": "play.example.huawei.com.c.cdnhwc3.com",
  "domain_source": {
    "protocol": "rtmp",
    "source_type": "huawei",
    "sources": [
      "play.example.huawei.com.o.hwcloudlive.com"
    ],
    "sources_priority": "first"
  },
  "domain_type": "pull",
  "region": "cn-north-1",
  "status": "off"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
