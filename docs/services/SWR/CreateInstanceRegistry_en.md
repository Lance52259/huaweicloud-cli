# CreateInstanceRegistry

Create Target Repository for Image Synchronization

- Service: SWR (SWR)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/registries`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise Repository Instance ID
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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR CreateInstanceRegistry --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR CreateInstanceRegistry --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "credential": {
      "access_key": "string",
      "access_secret": "string",
      "type": "string"
    },
    "description": "string",
    "dns_conf": {
      "hosts": {
        "{*}": "value"
      }
    },
    "insecure": true,
    "instance_id": "string",
    "name": "string",
    "project_id": "string",
    "region_id": "string",
    "type": "string",
    "url": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR CreateInstanceRegistry --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  id
    integer    Repository ID
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "id": 34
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
