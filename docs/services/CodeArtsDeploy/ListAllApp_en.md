# ListAllApp

Querying the Application List in a Project.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `POST /v1/applications/list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --page
    required    integer    body    Page number, indicating that the query starts from this page. The value of page is greater than or equal to 1.
  --project_id
    required    string    body    Project ID
  --size
    required    integer    body    Number of items displayed on each page. The default value is 1000.
  --group_id
    optional    string    body    Application group ID. Enter no_grouped to query ungrouped applications.
  --search
    optional    string    body    Search keywords, application name fuzzy matching.
  --sort_by
    optional    string    body    Sorting mode. The options are DESC and ASC. The default value is DESC.
  --sort_name
    optional    string    body    Sorting field: name|startTime
  --states.[N]
    optional    array<string>    body    Last execution status of the application.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsDeploy ListAllApp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy ListAllApp --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "group_id": "string",
    "page": 0,
    "project_id": "string",
    "search": "string",
    "size": 0,
    "sort_by": "string",
    "sort_name": "name",
    "states": [
      {}
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsDeploy ListAllApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Number of applications
  result.[N].id
    string    Application id
  result.[N].name
    string    Application name
  result.[N].duration
    string    Deployment duration
  result.[N].is_disable
    boolean    Whether the application is disabled
  result.[N].project_id
    string    Project ID
  result.[N].project_name
    string    Project name
  result.[N].is_care
    boolean    Whether application is saved to favorites
  result.[N].can_modify
    boolean    Whether user has permission to modify application
  result.[N].can_delete
    boolean    Whether user has permission to delete application
  result.[N].can_view
    boolean    Whether user has permission to view application
  result.[N].can_execute
    boolean    Whether user has permission to deploy
  result.[N].can_copy
    boolean    Whether user has permission to clone application
  result.[N].can_manage
    boolean    Whether user has permission to modify application permission
  result.[N].can_create_env
    boolean    Whether user has permission to create environment in application
  result.[N].can_disable
    boolean    Whether the user has permission to disable application
  result.[N].deploy_system
    string    Specifies the deployment type. The value can be deployTemplate, ansible, or shell.
  result.[N].create_user_id
    string    Creator user id
  result.[N].create_tenant_id
    string    Created tenant id
  result.[N].create_time
    string    Created time
  result.[N].update_time
    string    Updated tine
  result.[N].execution_time
    string    Latest execution time
  result.[N].end_time
    string    Deployment end time
  result.[N].execution_state
    string    Execution status
  result.[N].release_id
    integer    Release id
  result.[N].executor_id
    string    Executor user id
  result.[N].executor_nick_name
    string    Executor user name
  result.[N].arrange_infos.[N].id
    string    Task id
  result.[N].arrange_infos.[N].state
    string    Deployment task status
  result.[N].arrange_infos.[N].deploy_system
    string    Deployment task type
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "arrange_infos": [
        {
          "deploy_system": "deployTemplate",
          "id": "e700f15965694253940502911220d76b",
          "state": "failed"
        }
      ],
      "can_copy": true,
      "can_create_env": false,
      "can_delete": true,
      "can_disable": false,
      "can_execute": true,
      "can_manage": false,
      "can_modify": true,
      "can_view": true,
      "create_tenant_id": "208fbb09068e4820b9209ef9ff4da73d",
      "create_time": "2023-07-05 20:34:40.0",
      "create_user_id": "04ec4661a8df4359b50980a9c958c86d",
      "duration": "00:00:17",
      "end_time": "2023-08-18 09:40:33",
      "execution_state": "failed",
      "execution_time": "2023-08-18 09:40:16",
      "executor_id": "6baa7454109d47c192f22078fe6cda20",
      "id": "cb439d016d8641c8a44c177a121fad15",
      "is_care": false,
      "is_disable": true,
      "name": "Test",
      "nick_name": "A-B side account",
      "project_id": "1ff8aa6dda4643bd9cbdbb588fb24bde",
      "project_name": "project name",
      "release_id": 4,
      "update_time": "2023-08-02 14:20:30.0"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
