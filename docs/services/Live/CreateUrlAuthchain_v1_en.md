# CreateUrlAuthchain

Generates a signed URL.

- Service: Live (Live)
- API Version: v1
- Request: `POST /v1/{{project_id}}/auth/chain`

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
  --app
    required    string    body    Application name, which is the same as the *AppName* in an ingest or streaming URL.
  --domain
    required    string    body    Ingest or streaming domain name.
  --domain_type
    required    string    body    Domain name type.
  --stream
    required    string    body    Stream name, which is the same as the *StreamName* in an ingest or streaming URL.
  --check_level
    optional    integer    body    Signing method C is mandatory.
    Check level. The value of **LiveID** consists of *AppName* and *StreamName*, that is, <*app_name*>/<*stream_name*>.
    The options are as follows:
    - **3**: The system checks only **LiveID** but not the validity of the signed URL.
    - **5**: The system checks **LiveID** and the validity of **Timestamp**.
  --start_time
    optional    string    body    Start time of the valid access time defined by the user, for example, 2006-01-02T15:04:05Z07:00.
    If this parameter is not specified or is left empty, the current time is used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live CreateUrlAuthchain/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live CreateUrlAuthchain/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app": "string",
    "check_level": 3,
    "domain": "string",
    "domain_type": "pull",
    "start_time": "string",
    "stream": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live CreateUrlAuthchain/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  keychain.[N]
    array<string>    Generated signed URLs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "keychain": [
    "http://pull.domain.com/live/stream.flv?secret=xxx\u0026time=ttt",
    "rtmp://pull.domain.com/live/stream?secret=xxx\u0026time=ttt"
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Parameter verification failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
