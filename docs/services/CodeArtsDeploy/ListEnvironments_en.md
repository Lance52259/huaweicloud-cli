# ListEnvironments

Querying the Environment List of an Application.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v1/applications/{{application_id}}/environments`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --application_id
    required    string    path    Application ID
  --project_id
    required    string    query    Project ID
  --name
    optional    string    query    Environment name
  --page_index
    optional    integer    query    Page number, indicating that the query starts from this page. The value of page is greater than or equal to 1.
  --page_size
    optional    integer    query    Number of items displayed on each page. The value of size is less than or equal to 100.
  --sort_dir
    optional    string    query    Sorting mode. The options are DESC and ASC. The default value is DESC.
  --sort_key
    optional    string    query    Sorting field: NAME|USER_NAME|CREATE_TIME|NICK_NAME|. If this parameter is not transferred, the default sorting is used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsDeploy ListEnvironments --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy ListEnvironments --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "application_id": "value"
  },
  "query": {
    "name": "value",
    "page_index": 1,
    "page_size": 1,
    "project_id": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsDeploy ListEnvironments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
  total
    integer    number of environments
  result.[N].id
    string    Environment ID
  result.[N].name
    string    Environment name
  result.[N].description
    string    Environment description
  result.[N].os
    string    Operating system: windows|linux
  result.[N].project_id
    string    Project ID
  result.[N].nick_name
    string    Creator name
  result.[N].deploy_type
    integer    Specifies the deployment type. The value can be 0 (host) or 1 (kubernetes).
  result.[N].created_time
    string    Created time
  result.[N].instance_count
    integer    Number of hosts in the environment
  result.[N].created_by.user_id
    string    User ID
  result.[N].created_by.user_name
    string    User Name
  result.[N].permission.can_delete
    boolean    Indicates whether the user has the deletion permission.
  result.[N].permission.can_deploy
    boolean    Indicates whether the user has the deploy permission.
  result.[N].permission.can_edit
    boolean    Indicates whether the user has the edit permission.
  result.[N].permission.can_manage
    boolean    Indicates whether the user has the management permission.
  result.[N].permission.can_view
    boolean    Indicates whether the user has the view permission.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "created_by": {
        "user_id": "6baa7454109d47c192f22078fe6cda20",
        "user_name": "devcloud_devcloud_l00490255_01"
      },
      "created_time": "2023-06-20T16:53:29Z",
      "deploy_type": 0,
      "description": "",
      "id": "a0a2274acc4f482bb2ecf49f865879fa",
      "name": "casdasd",
      "nick_name": "A-B side account",
      "os": "linux",
      "permission": {
        "can_delete": true,
        "can_deploy": true,
        "can_edit": true,
        "can_manage": true,
        "can_view": true
      }
    }
  ],
  "status": "success",
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
