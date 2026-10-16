# ListDelayConfig

Queries the streaming domain name delay.

- Service: Live (Live)
- API Version: v1
- Request: `GET /v1/{{project_id}}/domain/delay`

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
  --play_domain
    required    string    query    Streaming domain name.
```

## Examples

1. Run `hcloud Live ListDelayConfig/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListDelayConfig/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "play_domain": "value"
  }
}
```

```bash
hcloud Live ListDelayConfig/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  play_domain
    string    Streaming domain name.
  delay_config.[N].app
    string    Application name. The default value is **live**.
  delay_config.[N].delay
    integer    Indicates the delay, in ms.
    
    The options are as follows:
    - **2000** (low)
    - **4000** (medium)
    - **6000** (high)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "delay_config": [
    {
      "app": "live",
      "delay": 6000
    }
  ],
  "play_domain": "pull.example.test.com"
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
