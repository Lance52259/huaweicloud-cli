# CreateOrganizationConformancePack

Create a new organization conformance package.

- Service: Config (Config)
- API Version: v1
- Request: `POST /v1/resource-manager/organizations/{{organization_id}}/conformance-packs`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Specifies the language of organization conformance package information. The default name is **en-us**.
  --organization_id
    required    string    path    Specifies the organization ID.
  --name
    required    string    body    Organization conformance package name
  --excluded_accounts.[N]
    optional    array<string>    body    The excluded accounts for conformance package deployment
  --template_body
    optional    string    body    The content of a custom conformance package
  --template_key
    optional    string    body    The name of a predefined conformance package
  --template_uri
    optional    string    body    The OBS address of a conformance package
  --vars_structure.[N].var_key
    optional    string    body    Specifies the name of a parameter.
  --vars_structure.[N].var_value
    optional    object    body    Specifies the value of a parameter.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config CreateOrganizationConformancePack --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config CreateOrganizationConformancePack --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "excluded_accounts": [
      {}
    ],
    "name": "string",
    "template_body": "string",
    "template_key": "string",
    "template_uri": "string",
    "vars_structure": [
      {
        "var_key": "string",
        "var_value": {}
      }
    ]
  },
  "path": {
    "organization_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config CreateOrganizationConformancePack --cli-profile=profileName --cli-jsonInput=request.json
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
  vars_structure.[N].var_key
    string    Specifies the name of a parameter.
  vars_structure.[N].var_value
    object    Specifies the value of a parameter.
  created_at
    string    The creation time of an organization conformance package
  updated_at
    string    The update time of an organization conformance package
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
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
