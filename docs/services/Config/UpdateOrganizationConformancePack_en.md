# UpdateOrganizationConformancePack

Update organization conformance packages of a user.

- Service: Config (Config)
- API Version: v1
- Request: `PUT /v1/resource-manager/organizations/{{organization_id}}/conformance-packs/{{conformance_pack_id}}`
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
  --name
    required    string    body    Organization conformance package name
  --excluded_accounts.[N]
    optional    array<string>    body    Excluded accounts for conformance package deployment
  --vars_structure.[N].var_key
    optional    string    body    Specifies the name of a parameter.
  --vars_structure.[N].var_value
    optional    object    body    Specifies the value of a parameter.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config UpdateOrganizationConformancePack --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config UpdateOrganizationConformancePack --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "excluded_accounts": [
      {}
    ],
    "name": "value",
    "vars_structure": [
      {
        "var_key": "value",
        "var_value": "value"
      }
    ]
  },
  "path": {
    "conformance_pack_id": "value",
    "organization_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config UpdateOrganizationConformancePack --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  created_at
    string    The creation time of an organization conformance package
  org_conformance_pack_id
    string    Organization conformance package ID
  org_conformance_pack_name
    string    Organization conformance package name
  org_conformance_pack_urn
    string    The unique identifier of resources in an organization conformance package
  organization_id
    string    Organization ID
  owner_id
    string    The creator of an organization conformance package
  updated_at
    string    The update time of an organization conformance package
  vars_structure
    array    Parameters of a conformance package
  vars_structure.var_key
    string    Specifies the name of a parameter.
  vars_structure.var_value
    object    Specifies the value of a parameter.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "string",
  "org_conformance_pack_id": "string",
  "org_conformance_pack_name": "string",
  "org_conformance_pack_urn": "string",
  "organization_id": "string",
  "owner_id": "string",
  "updated_at": "string",
  "vars_structure": [
    {
      "var_key": "string",
      "var_value": {}
    }
  ]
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
