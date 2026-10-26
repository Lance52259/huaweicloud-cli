# DeleteDevServerJobs

This API is used to remove multiple Lite Server jobs. It is used when multiple Lite Server jobs are completed, incorrectly configured, or resources need to be cleared. Before using this API, ensure that the target Lite Server job exists and you have the administrator permissions. After the deletion, the specified Lite Server job is permanently removed, and related resources and configurations are cleared. If the target Lite Server job does not exist, you do not have the required permission, or the request parameters are incorrect, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/dev-servers/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_ids.[N]
    optional    array<string>    body    ID list of DevServer tasks to be deleted.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts DeleteDevServerJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts DeleteDevServerJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "job_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts DeleteDevServerJobs --cli-profile=profileName --cli-jsonInput=request.json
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
