# UpdateInstanceRegistry

Update Target Repository for Image Synchronization

- Service: SWR (SWR)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}/registries/{{registry_id}}`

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
  --credential.access_key
    required    string    body    Access ID
  --credential.access_secret
    required    string    body    Access password
  --credential.type
    required    string    body    Authentication method, currently supports basic
  --insecure
    required    boolean    body    Whether to verify the remote certificate
  --name
    required    string    body    Target repository name, consisting of 1-64 characters, including uppercase and lowercase letters, digits, Chinese characters, hyphens, and underscores.
  --type
    required    string    body    Repository type, options are swr-pro (open-source Harbor repository), swr-pro-internal (SWR enterprise edition repository), huawei-SWR (SWR shared edition repository)
  --url
    required    string    body    URL of the target repository
  --description
    optional    string    body    Description of the target repository
  --dns_conf.hosts.{*}
    optional    string    body    Host mapping, key is the domain name, value is the corresponding IP address
  --instance_id
    optional    string    body    Enterprise repository instance ID, required when type is swr-pro-internal
  --project_id
    optional    string    body    Project ID of the enterprise repository instance, required when type is swr-pro-internal
  --region_id
    optional    string    body    Region ID, required when type is swr-pro-internal
```

## Examples

1. Run `hcloud SWR UpdateInstanceRegistry --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR UpdateInstanceRegistry --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "credential": {
      "access_key": "value",
      "access_secret": "value",
      "type": "value"
    },
    "description": "value",
    "dns_conf": {
      "hosts": {
        "{*}": "value"
      }
    },
    "insecure": true,
    "instance_id": "value",
    "name": "value",
    "project_id": "value",
    "region_id": "value",
    "type": "value",
    "url": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "registry_id": 1
  }
}
```

```bash
hcloud SWR UpdateInstanceRegistry --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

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
