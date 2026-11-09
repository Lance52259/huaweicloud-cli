# ShowTrackedResourceDetail

Querying a specific resource  recorded by the resource recorder in the current account

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/tracked-resources/{{resource_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --resource_id
    required    string    path    Specifies the resource ID.
```

## Examples

```bash
hcloud Config ShowTrackedResourceDetail --cli-profile=profileName --domain_id=value --resource_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Specifies the resource ID.
  name
    string    Specifies the resource name.
  provider
    string    Specifies the provider name.
  type
    string    Specifies the resource type.
  region_id
    string    Specifies the region ID.
  project_id
    string    Specifies the project ID in OpenStack.
  project_name
    string    Specifies the project name in OpenStack.
  ep_id
    string    Specifies the enterprise project ID.
  ep_name
    string    Specifies the enterprise project name.
  checksum
    string    Specifies the resource checksum.
  created
    string    Specifies the time when the resource is created.
  updated
    string    Specifies the time when the resource is updated.
  provisioning_state
    string    Specifies the status of the operation that causes the resource change.
  tags.{*}
    string    Specifies the resource tag.
  properties.{*}
    object    Specifies the resource properties.
  state
    string    Resource state. The value can be normal or deleted.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "checksum": "3a0075409edb156a74e041b7479f0d5993be1d62b4ccd2af3a1dd01ec80c8b39",
  "created": "2019-11-20T06:24:43Z",
  "ep_id": "0",
  "ep_name": "default",
  "id": "00337e93-82d1-40ca-911f-07cff94587cc",
  "name": "dev_machine",
  "project_id": "39c2af998c334ed6bcbb75b27318f7cc",
  "project_name": "regionid1",
  "properties": {
    "cidr": "192.168.0.0/16",
    "status": "OK"
  },
  "provider": "vpc",
  "provisioning_state": "Succeeded",
  "region_id": "regionid1",
  "tags": {
    "usage": "mm1"
  },
  "type": "vpcs",
  "updated": "2020-07-17T08:30:52Z"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
