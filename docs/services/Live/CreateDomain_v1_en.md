# CreateDomain

This API is used to create a streaming domain name or ingest domain name. You can create up to 64 domain names.

- Service: Live (Live)
- API Version: v1
- Request: `POST /v1/{{project_id}}/domain`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Region-Type
    optional    string    header    Region-Type, which is transmitted through a pass-through service route. Generally, only domain names of the standby region can be created. If this parameter is set to backup, domain names of other regions can be created.
  --domain
    required    string    body    Domain name.
  --domain_type
    required    string    body    Domain type
    - pull: streaming domain name
    - push: ingest domain name
  --region
    required    string    body    Live center to which a live streaming channel belongs.
  --enterprise_project_id
    optional    string    body    Enterprise project ID.
  --pull_protocol
    optional    string    body    Stream pull protocol supported by the domain name. This parameter is valid only when **domain_type** is set to **pull**.
    If this parameter is not specified, FLV and RTMP are supported by default.
    - flv_rtmp: FLV and RTMP
    - hls: HLS
  --service_area
    optional    string    body    Domain name application region
    - mainland_china: applicable in the Chinese mainland
    - outside_mainland_china: applicable outside the Chinese mainland
    - global: applicable in the Global acceleration
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live CreateDomain/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live CreateDomain/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "domain": "string",
    "domain_type": "pull",
    "enterprise_project_id": "string",
    "pull_protocol": "flv_rtmp",
    "region": "cn-north-1",
    "service_area": "mainland_china"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live CreateDomain/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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

### Successful response example (HTTP 201)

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
  "status": "configuring"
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
