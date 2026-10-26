# DeleteOrganizationConformancePack

Delete organization conformance packages of a user.

- Service: Config (Config)
- API Version: v1
- Request: `DELETE /v1/resource-manager/organizations/{{organization_id}}/conformance-packs/{{conformance_pack_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --conformance_pack_id
    required    string    path    Specifies the ID of an assignment package.
  --organization_id
    required    string    path    Specifies the organization ID.
```

## Examples

```bash
hcloud Config DeleteOrganizationConformancePack --cli-profile=profileName --conformance_pack_id=value --organization_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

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
### Error response example (HTTP 404)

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
