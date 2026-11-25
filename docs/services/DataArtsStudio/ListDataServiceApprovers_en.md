# ListDataServiceApprovers

This API is used to obtain the reviewer list.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/service/authorizeapply/approver`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --Dlm-Type
    optional    string    header    Specifies the version type of the data service. The value can be SHARED or EXCLUSIVE.
  --approver_name
    optional    string    query    Approver name.
  --page
    optional    integer    query    Page
  --size
    optional    integer    query    Number of records on each page.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListDataServiceApprovers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListDataServiceApprovers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "approver_name": "value",
    "page": 1,
    "size": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListDataServiceApprovers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_records
    string    Total records
  size
    integer    Entries per page
  total_pages
    integer    Total number of pages.
  approvers.[N].id
    string    Approver ID.
  approvers.[N].email
    string    Email
  approvers.[N].department
    string    Department
  approvers.[N].description
    string    Description.
  approvers.[N].character
    string    Role
  approvers.[N].approver_name
    string    Approver name
  approvers.[N].user_id
    string    User ID
  approvers.[N].user_name
    string    Username
  approvers.[N].phone_number
    string    Phone number.
  approvers.[N].create_by
    string    Creator
  approvers.[N].create_time
    integer    Creation time.
  approvers.[N].app_name
    string    app_name
  approvers.[N].topic_urn
    string    topic_urn
  approvers.[N].template_id
    string    template_id
  approvers.[N].project_id
    string    The project ID.
  approvers.[N].approver_type
    integer    Reviewer Type
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "approvers": [
    "string"
  ],
  "size": 2,
  "total_pages": 1,
  "total_records": "2"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
