# ListDevServerJobs

This API is used to obtain the Lite Server job list and filter jobs by status and ID. It is used when you need to view the brief information about multiple Lite Server jobs. For example, you can use this API to obtain the jobs that meet the filter criteria during job status monitoring, troubleshooting, or routine management. Before using this API, ensure that you have the view permission. After the query, the API returns the Lite Server jobs that meet the search criteria, including the ID, status, and creation time. If you do not have the required permission or the request parameters are incorrect, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dev-servers/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    optional    string    query    **Definition**: Lite Server job ID.
    **Constraints**: None
    **Range**: 1 to 64 characters
    **Default Value**: N/A
  --name
    optional    string    query    **Definition**: Lite Server job name.
    **Constraints**: None
    **Range**: N/A
    **Default Value**: N/A
  --status
    optional    string    query    **Definition**: Lite Server job status.
    **Constraints**: None
    **Range**: N/A
    **Default Value**: N/A
  --type
    optional    string    query    **Definition**: Lite Server job type.
    **Constraints**: None
    **Range**: N/A
    **Default Value**: N/A
  --visible
    optional    boolean    query    **Definition**: Visible or not.
    **Constraints**: bool
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListDevServerJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListDevServerJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "name": "value",
    "status": "value",
    "type": "value",
    "visible": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListDevServerJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  current
    integer    **Definition**: Current page number.
    **Range**: N/A
  data.[N].id
    string    Task ID.
  data.[N].name
    string    Task name.
  data.[N].user_name
    string    Username.
  data.[N].description
    string    Task description.
  data.[N].type
    string    **Definition**: Task type.
    **Range**: **COMMON**, **SERVICE_DEPLOY**, and others.
  data.[N].status
    string    **Definition**: Task status.
    **Range**: **PROCESSING**, **FINISHED**, and **DELETED**.
  data.[N].abnormal_count
    integer    Number of nodes where the task fails.
  data.[N].create_at
    integer    Creation time.
  data.[N].update_at
    integer    Update time.
  pages
    integer    **Definition**: Total number of pages.
    **Range**: N/A
  size
    integer    **Definition**: Number of records on each page.
    **Range**: N/A
  total
    integer    **Definition**: Total number of records.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "current": 1,
  "data": [
    {
      "abnormal_count": 0,
      "create_at": 1749536420547,
      "id": "03af7361-5cba-44d4-b29b-4dcc5d9dff51",
      "name": "software-upgrade-792a",
      "status": "FINISHED",
      "type": "ASCEND_SOFTWARE_UPGRADE",
      "update_at": 1749536603947,
      "user_name": "modelarts_user"
    },
    {
      "abnormal_count": 0,
      "create_at": 1749523685137,
      "description": "POC",
      "id": "62c89f77-fc81-45a8-9647-d6e457e73954",
      "name": "diagnosis-81ef",
      "status": "FINISHED",
      "type": "ASCEND_DIAGNOSIS",
      "update_at": 1749523899848,
      "user_name": "modelarts_user"
    }
  ],
  "pages": 1,
  "size": 2,
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
