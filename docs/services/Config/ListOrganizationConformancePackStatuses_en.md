# ListOrganizationConformancePackStatuses

View deployment status of a user's organization conformance packages.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/organizations/{{organization_id}}/conformance-packs/statuses`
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

Run `hcloud Config ListOrganizationConformancePackStatuses --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ListOrganizationConformancePackStatuses --skeleton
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
hcloud Config ListOrganizationConformancePackStatuses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  statuses.[N].org_conformance_pack_id
    string    Organization conformance package ID
  statuses.[N].org_conformance_pack_name
    string    Organization conformance package name
  statuses.[N].state
    string    Deployment status of an organization conformance package
  statuses.[N].error_message
    string    An error message for deploying or deleting an organization conformance package
  statuses.[N].created_at
    string    The creation time of an organization conformance package
  statuses.[N].updated_at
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
  "page_info": {
    "current_count": 1,
    "next_marker": null
  },
  "statuses": [
    {
      "created_at": "2023-08-16T03:13:50Z",
      "error_message": null,
      "org_conformance_pack": "org_conformance_pack_name-e35r",
      "org_conformance_pack_id": "d02b7fa9d5a74e638c1402d0868f71fd",
      "state": "CREATE_SUCCESSFUL",
      "updated_at": "2023-08-16T03:13:50Z"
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
