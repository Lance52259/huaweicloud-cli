# ListOrganizationConformancePacks

List organization conformance packages of a user.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/organizations/{{organization_id}}/conformance-packs`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --organization_id
    required    string    path    Specifies the organization ID.
  --conformance_pack_name
    optional    string    query    Specifies the assignment package name.
  --limit
    optional    integer    query    Specifies the maximum number of records to return.
  --marker
    optional    string    query    Specifies the pagination parameter. You can use the marker value returned in the previous request as the number of the first page of records to return in this request.
  --organization_conformance_pack_id
    optional    string    query    Organization conformance package ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config ListOrganizationConformancePacks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ListOrganizationConformancePacks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "organization_id": "value"
  },
  "query": {
    "conformance_pack_name": "value",
    "limit": 1,
    "marker": "value",
    "organization_conformance_pack_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config ListOrganizationConformancePacks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  organization_conformance_packs.[N].org_conformance_pack_id
    string    Organization conformance package ID
  organization_conformance_packs.[N].org_conformance_pack_name
    string    Organization conformance package name
  organization_conformance_packs.[N].owner_id
    string    The creator of an organization conformance package
  organization_conformance_packs.[N].organization_id
    string    Organization ID
  organization_conformance_packs.[N].org_conformance_pack_urn
    string    The unique identifier of resources in an organization conformance package
  organization_conformance_packs.[N].vars_structure.[N].var_key
    string    Specifies the name of a parameter.
  organization_conformance_packs.[N].vars_structure.[N].var_value
    object    Specifies the value of a parameter.
  organization_conformance_packs.[N].created_at
    string    The creation time of an organization conformance package
  organization_conformance_packs.[N].updated_at
    string    The update time of an organization conformance package
  page_info.current_count
    integer    Specifies the resource quantity on the current page.
  page_info.next_marker
    string    Specifies the marker value of the next page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "organization_conformance_packs": [
    {
      "created_at": "2023-02-28T09:39:19Z",
      "org_conformance_pack_id": "d02b7fa9d5a74e638c1402d0868f71fd",
      "org_conformance_pack_name": "org_conformance_pack_name-e35r",
      "org_conformance_pack_urn": "rms::a1b2c043fab784a45ad88f5ef6a4bdaas:organizationConformancePack:o-doxbpkzqsdd51ti1k27w2y8fitakrknp/d02b7fa9d5a74e638c1402d0868f71fd",
      "organization_id": "o-doxbpkzqsdd51ti1k27w2y8fitakrknp",
      "owner_id": "a1b2c043fab784a45ad88f5ef6a4bdaas",
      "updated_at": "2023-02-28T09:39:19Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": null
  }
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
