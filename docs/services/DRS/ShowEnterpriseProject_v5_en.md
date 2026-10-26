# ShowEnterpriseProject

This API is used to query the enterprise projects.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/enterprise-projects`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --domain_id
    optional    string    query    ID of the account to which the IAM user belongs. This parameter is mandatory for the op_service permission and optional for non-op_service permissions.
  --limit
    optional    integer    query    Number of items displayed on each page. The default value is 10. The value ranges from 1 to 1000.
  --name
    optional    string    query    Specifies the enterprise project name. Fuzzy search is supported.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be no less than 0. Default value: **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ShowEnterpriseProject/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ShowEnterpriseProject/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ShowEnterpriseProject/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number.
  enterprise_project_list.[N].id
    string    Enterprise project ID. The value **0** indicates the default enterprise project.
  enterprise_project_list.[N].name
    string    Enterprise project name.
  enterprise_project_list.[N].description
    string    Description.
  enterprise_project_list.[N].status
    string    Enterprise project status.
    - **1**: enabled.
    - **2**: disabled.
  enterprise_project_list.[N].created_at
    string    Creation time, for example, 2023-01-20T07:18:26Z.
  enterprise_project_list.[N].updated_at
    string    Update time, for example, 2023-03-01T09:42:02Z.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 113,
  "enterprise_project_list": [
    {
      "id": "0",
      "name": "default",
      "status": "1"
    },
    {
      "created_at": "2023-01-20T07:18:26Z",
      "id": "2d8315f3-f25f-4481-a867-b7ef05a4b9c2",
      "name": "eps_test_new_renaming",
      "status": "1",
      "updated_at": "2023-01-20T15:32:29Z"
    },
    {
      "created_at": "2022-09-27T02:41:22Z",
      "id": "81b344c4-5644-485b-8ea7-398f3b8013cf",
      "name": "(!@$%^-_=+[{}]:,./?~#*;|)",
      "status": "1",
      "updated_at": "2023-03-01T09:42:02Z"
    },
    {
      "created_at": "2022-02-25T08:04:44Z",
      "id": "59add094-0be7-49d0-a3ee-22de62f7eb4c",
      "name": "DDS-test01_01",
      "status": "1",
      "updated_at": "2022-07-13T03:45:24Z"
    },
    {
      "created_at": "2022-02-25T07:39:05Z",
      "description": "gaussdb_test02",
      "id": "6e2795dd-6fd1-4413-9038-cf1c1acc0940",
      "name": "gaussdb_test02",
      "status": "1",
      "updated_at": "2022-02-25T07:39:05Z"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
