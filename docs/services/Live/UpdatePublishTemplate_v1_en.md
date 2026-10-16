# UpdatePublishTemplate

Adds and overwrites stream notification configurations.

- Service: Live (Live)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/notifications/publish`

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
  --domain
    required    string    query    Ingest domain name.
  --url
    required    string    body    Callback URL.
  --auth_sign_key
    optional    string    body    Authentication key.
  --call_back_area
    optional    string    body    Area where the server for receiving callback notifications is located.
    The options are as follows:
    - **mainland_china**: Chinese mainland
    - **outside_mainland_china**: outside the Chinese mainland
  --call_back_ssl_ca
    optional    string    body    The client verifies the trusted certificate of the server. This parameter is mandatory when **call_back_ssl_verify** is set to **true**.
  --call_back_ssl_verify
    optional    boolean    body    Whether to enable the SSL server certificate verification. This parameter is valid only when the callback URL uses HTTPS.
```

## Examples

1. Run `hcloud Live UpdatePublishTemplate/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live UpdatePublishTemplate/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "auth_sign_key": "value",
    "call_back_area": "value",
    "call_back_ssl_ca": "value",
    "call_back_ssl_verify": true,
    "url": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain": "value"
  }
}
```

```bash
hcloud Live UpdatePublishTemplate/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
