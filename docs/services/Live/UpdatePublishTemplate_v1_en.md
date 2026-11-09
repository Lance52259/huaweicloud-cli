# UpdatePublishTemplate

Adds and overwrites stream notification configurations.

- Service: Live (Live)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/notifications/publish`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live UpdatePublishTemplate/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live UpdatePublishTemplate/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auth_sign_key": "string",
    "call_back_area": "mainland_china",
    "call_back_ssl_ca": "-----BEGIN CERTIFICATE-----\r\nMIID....\r\n-----END CERTIFICATE-----",
    "call_back_ssl_verify": true,
    "url": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live UpdatePublishTemplate/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
