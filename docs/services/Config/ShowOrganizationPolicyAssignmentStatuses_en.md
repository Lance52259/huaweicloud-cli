# ShowOrganizationPolicyAssignmentStatuses

This API is used to querying statuses of organization assignments.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/organizations/{{organization_id}}/policy-assignment-statuses`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --organization_id
    required    string    path    Specifies the organization ID.
  --limit
    optional    integer    query    Specifies the maximum number of records to return.
  --marker
    optional    string    query    Specifies the pagination parameter. You can use the marker value returned in the previous request as the number of the first page of records to return in this request.
  --organization_policy_assignment_id
    optional    string    query    Specifies the organization assignment id.
  --organization_policy_assignment_name
    optional    string    query    Specifies the organization assignment name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config ShowOrganizationPolicyAssignmentStatuses --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ShowOrganizationPolicyAssignmentStatuses --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "organization_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "organization_policy_assignment_id": "value",
    "organization_policy_assignment_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config ShowOrganizationPolicyAssignmentStatuses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  value.[N].organization_policy_assignment_id
    string    Specifies the organization assignment ID.
  value.[N].organization_policy_assignment_name
    string    Specifies the organization assignment name.
  value.[N].organization_policy_assignment_status
    string    Specifies the status of the organization assignment.
  value.[N].error_code
    string    Specifies the error code returned when an organization assignment fails to be created or updated.
  value.[N].error_message
    string    Specifies the error message displayed when an organization assignment fails to be created or updated.
  value.[N].created_at
    string    Specifies the creation time.
  value.[N].updated_at
    string    Specifies the update time.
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
    "next_marker": "CAESIGQwMmI3ZmE5ZDVhNzRlNjM4YzE0MDJkMDg2OGY3MWZkGgTnpS5u"
  },
  "value": [
    {
      "created_at": "2023-01-17T09:38:26.165Z",
      "error_code": "null,",
      "error_message": "null,",
      "organization_policy_assignment_id": "9642977cef864971b3b00ad56621a15f",
      "organization_policy_assignment_name": "allowed-images-by-id",
      "organization_policy_assignment_status": "CREATE_SUCCESSFUL",
      "updated_at": "2023-01-17T09:38:26.165Z"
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
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
