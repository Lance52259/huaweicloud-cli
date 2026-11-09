# ShowOrganizationConformancePack

Obtain details of an organization conformance package based on an ID.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/organizations/{{organization_id}}/conformance-packs/{{conformance_pack_id}}`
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
hcloud Config ShowOrganizationConformancePack --cli-profile=profileName --conformance_pack_id=value --organization_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  org_conformance_pack_id
    string    Organization conformance package ID
  org_conformance_pack_name
    string    Organization conformance package name
  owner_id
    string    The creator of an organization conformance package
  organization_id
    string    Organization ID
  org_conformance_pack_urn
    string    The unique identifier of resources in an organization conformance package
  excluded_accounts.[N]
    array<string>    Excluded accounts for conformance package deployment
  vars_structure.[N].var_key
    string    Specifies the name of a parameter.
  vars_structure.[N].var_value
    object    Specifies the value of a parameter.
  created_at
    string    The creation time of an organization conformance package
  updated_at
    string    The update time of an organization conformance package
  template_key
    string    The name of a predefined conformance package
  template_uri
    string    The OBS address of a conformance package
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2023-02-28T09:39:19Z",
  "org_conformance_pack_id": "d02b7fa9d5a74e638c1402d0868f71fd",
  "org_conformance_pack_name": "org_conformance_pack_name-e35r",
  "org_conformance_pack_urn": "rms::a1b2c043fab784a45ad88f5ef6a4bdaas:organizationConformancePack:o-doxbpkzqsdd51ti1k27w2y8fitakrknp/d02b7fa9d5a74e638c1402d0868f71fd",
  "organization_id": "o-doxbpkzqsdd51ti1k27w2y8fitakrknp",
  "owner_id": "a1b2c043fab784a45ad88f5ef6a4bdaas",
  "updated_at": "2023-02-28T09:39:19Z"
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
