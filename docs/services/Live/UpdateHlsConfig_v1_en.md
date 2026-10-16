# UpdateHlsConfig

Modifies the HLS configuration of a domain name.

- Service: Live (Live)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/domain/hls`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Access-Control-Allow-External
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-External** must be carried to access the service.
  --Access-Control-Allow-Internal
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-Internal** must be carried to access the service.
  --X-Project-Id
    optional    string    header    Project ID. This parameter is mandatory for AK/SK authentication.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --push_domain
    required    string    body    Ingest domain name
  --application.[N].hls_fragment
    optional    integer    body    HLS segment duration, in second.
  --application.[N].hls_min_frags
    optional    integer    body    Minimum number of TS segments in each M3U8 file
  --application.[N].hls_ts_count
    optional    integer    body    Number of TS segments in each M3U8 file
  --application.[N].name
    optional    string    body    App name. The default value is **live**.
```

## Examples

1. Run `hcloud Live UpdateHlsConfig/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live UpdateHlsConfig/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "application": [
      {
        "hls_fragment": 1,
        "hls_min_frags": 1,
        "hls_ts_count": 1,
        "name": "value"
      }
    ],
    "push_domain": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Live UpdateHlsConfig/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  push_domain
    string    Ingest domain name
  application.[N].name
    string    App name. The default value is **live**.
  application.[N].hls_fragment
    integer    HLS segment duration, in second.
  application.[N].hls_ts_count
    integer    Number of TS segments in each M3U8 file
  application.[N].hls_min_frags
    integer    Minimum number of TS segments in each M3U8 file
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "application": [
    {
      "hls_fragment": 3,
      "hls_min_frags": 3,
      "hls_ts_count": 10,
      "name": "string"
    }
  ],
  "push_domain": "push.example.com"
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
