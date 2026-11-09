# ModifyDomainStreamBackup

This API is used to configure the primary/secondary stream settings for a domain name. It allows multiple streams to be pushed under the same stream name, with priorities assigned sequentially. Stream priorities can also be reorganized manually.

- Service: Live (Live)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/domain/stream-backup`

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
  --publish_domain
    required    string    body    **Definition**
    Ingest domain name.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 255 characters
    **Default Value**
    N/A
  --stream_backup_enable
    required    boolean    body    **Definition**
    Primary/standby stream switch.
    **Constraints**
    N/A
    **Range**
    - **true**: The primary/standby stream function is enabled.
    - **false**: The primary/standby stream function is disabled.
    **Default Value**
    false
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ModifyDomainStreamBackup/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ModifyDomainStreamBackup/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "publish_domain": "string",
    "stream_backup_enable": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ModifyDomainStreamBackup/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  publish_domain
    string    **Definition**
    Ingest domain name.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 255 characters
    **Default Value**
    N/A
  stream_backup_enable
    boolean    **Definition**
    Primary/standby stream switch.
    **Constraints**
    N/A
    **Range**
    - **true**: The primary/standby stream function is enabled.
    - **false**: The primary/standby stream function is disabled.
    **Default Value**
    false
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "publish_domain": "live.push.example.com",
  "stream_backup_enable": true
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
