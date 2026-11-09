# UpdateTask

Update a test suite

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `PUT /v4/{{project_uuid}}/tasks/{{task_uri}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_uuid
    required    string    path    Project ID
  --task_uri
    required    string    path    Test suite URI
  --assign_case_uris.[N]
    optional    array<string>    body    Task-associated test case URI array, CloudDragon environment
  --case_operation_info.set_up_cases_info.[N].case_uri
    optional    string    body    Test Case URI
  --case_operation_info.set_up_cases_info.[N].is_available
    optional    boolean    body    Whether Available
  --case_operation_info.tear_down_cases_info.[N].case_uri
    optional    string    body    Test Case URI
  --case_operation_info.tear_down_cases_info.[N].is_available
    optional    boolean    body    Whether Available
  --case_operation_info.test_cases_info.[N].case_uri
    optional    string    body    Test Case URI
  --case_operation_info.test_cases_info.[N].is_available
    optional    boolean    body    Whether Available
  --description
    optional    string    body    Description
  --execute_type
    optional    integer    body    Execution Type: 0-Smoke, 1-Scheduled
  --execute_way
    optional    integer    body    Execution Mode: 1-Serial, 2-Parallel
  --ext_param
    optional    string    body    Extended Parameters
  --is_async
    optional    boolean    body    Whether asynchronous
  --module_id
    optional    string    body    Module ID
  --module_name
    optional    string    body    Module Name
  --name
    optional    string    body    Name
  --number
    optional    string    body    Number
  --only_update_status
    optional    boolean    body    Whether to only update the test suite status
  --owner_id
    optional    string    body    Handler/Owner ID
  --parent_uri
    optional    string    body    Parent Task URI
  --plan_end_timestamp
    optional    integer    body    Planned end timestamp. When -1 is passed, the time is set to null
  --plan_start_timestamp
    optional    integer    body    Planned start timestamp. When -1 is passed, the time is set to null
  --region
    optional    string    body    Region
  --release_dev
    optional    string    body    Release Version
  --service_type
    optional    integer    body    Service Type: 0-Functional Testing, 1-API Testing, 11-Performance Testing
  --stage
    optional    string    body    Test Stage
  --status_code
    optional    integer    body    Status Code
  --tags.[N]
    optional    array<string>    body    Tag IDs
  --test_case_condition
    optional    string    body    Dynamic task test case filter condition
  --uri
    optional    string    body    Specifies the URI of the task to be created
  --version_uri
    optional    string    body    Branch/Iteration URI
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest UpdateTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest UpdateTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "assign_case_uris": [
      {}
    ],
    "case_operation_info": {
      "set_up_cases_info": [
        {
          "case_uri": "001rv9521lf1",
          "is_available": true
        }
      ],
      "tear_down_cases_info": [
        {
          "case_uri": "001rv9521lf1",
          "is_available": true
        }
      ],
      "test_cases_info": [
        {
          "case_uri": "001rv9521lf1",
          "is_available": true
        }
      ]
    },
    "description": "Description",
    "execute_type": 1,
    "execute_way": 1,
    "ext_param": "Extended Parameters",
    "is_async": true,
    "module_id": "hyuiugifdso",
    "module_name": "Module01",
    "name": "Name01",
    "number": "Number01",
    "only_update_status": true,
    "owner_id": "efdb403066474ab08836b9eaa23bca",
    "parent_uri": "00rt40cvpkq",
    "plan_end_timestamp": 1660617261016,
    "plan_start_timestamp": 1660617231016,
    "region": "cn-north-7",
    "release_dev": "Version01",
    "service_type": 0,
    "stage": "alpha",
    "status_code": 1,
    "tags": [
      {}
    ],
    "test_case_condition": "[{\"fieldName\": \"autoType\", \"fieldValue\": \"0\", \"operator\": \"=\"}]",
    "uri": "uri",
    "version_uri": "912312pbu6aaf"
  },
  "path": {
    "project_uuid": "value",
    "task_uri": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest UpdateTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    External, success|error; internal, ok|failed
  result.value
    string    -
  error.code
    string    Error code of a service failure.
  error.reason
    string    Business failure message
  request_id
    string    The value is transferred by the interface invoking party. You are advised to use the UUID to ensure the uniqueness of the request.
  server_address
    string    This attribute is available only for internal interfaces.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "request_id": "string",
  "result": {
    "value": "string"
  },
  "server_address": "string",
  "status": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
