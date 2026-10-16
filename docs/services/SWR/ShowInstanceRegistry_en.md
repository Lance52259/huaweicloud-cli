# ShowInstanceRegistry

Get Details of Target Repository for Image Synchronization

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/registries/{{registry_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise Repository Instance ID
  --registry_id
    required    integer    path    Synchronized Repository ID
```

## Examples

```bash
hcloud SWR ShowInstanceRegistry --cli-profile=profileName --project_id=value --instance_id=value --registry_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    Repository ID
  name
    string    Repository name
  description
    string    Repository description
  region_id
    string    Region ID
  instance_id
    string    Instance ID
  type
    string    Repository type
  url
    string    Repository URL
  credential.type
    string    Authentication method, currently supports basic
  credential.access_key
    string    Access ID
  credential.access_secret
    string    Access password
  insecure
    boolean    Whether to verify the remote certificate
  status
    string    Repository status, healthy or unhealthy
  created_at
    string    Creation time
  updated_at
    string    Update time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2020-10-16T08:36:06.973474Z",
  "credential": {
    "access_key": "admin",
    "access_secret": "*****",
    "type": "basic"
  },
  "description": "",
  "id": 5,
  "insecure": true,
  "instance_id": "abc",
  "name": "test",
  "region_id": "cn-north-7",
  "status": "healthy",
  "type": "swr-pro",
  "updated_at": "2020-12-03T11:23:39.106998Z",
  "url": "http://192.168.0.123:30000"
}
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
