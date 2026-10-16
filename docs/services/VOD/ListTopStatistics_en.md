# ListTopStatistics

Querying statistics on the top N media files

- Service: VOD (VOD)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/asset/top-statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --date
    required    string    query    Query date. The format is yyyymmdd.
    - The value of date must be the previous day or earlier.
    - You can query data of the past month.
  --domain
    required    string    query    Queries domain names. Only one or all domain names can be queried.
    
    Possible values:
    - Single acceleration domain name. The format is as follows: example.test1.com.
    - ALL: All domain names under a tenant are queried.
```

## Examples

```bash
hcloud VOD ListTopStatistics --cli-profile=profileName --project_id=value --date=value --domain=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  top_urls.[N].value
    integer    Total number of playback times
  top_urls.[N].asset_id
    string    Media file ID.
  top_urls.[N].title
    string    Media file name
  top_urls.[N].duration
    integer    Media file duration
    
    Unit: second
  top_urls.[N].duration_ms
    integer    Video duration, in milliseconds.
  top_urls.[N].size
    integer    Size of the original media file
    
    Unit: byte
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "top_urls": [
    {
      "asset_id": "548b6023bf2cc925bd64343f04ca0f88",
      "duration": 0,
      "duration_ms": 0,
      "size": 0,
      "title": "test",
      "value": 0
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
