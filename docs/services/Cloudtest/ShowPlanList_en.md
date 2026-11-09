# ShowPlanList

Queries the test plan list in a project (V2).

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `GET /v2/projects/{{project_id}}/plans`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    Number of items displayed on each page. A maximum of 200 items are supported.
  --offset
    required    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --branch_uri
    optional    string    query    branch uri, default master
  --current_stage
    optional    string    query    Test plan stage (create, design, execute, or report)
  --fix_version_ids
    optional    string    query    Iterations associated with the test plan. Iteration IDs are separated by commas.
  --name
    optional    string    query    Used for fuzzy query (for test plan names)
  --query_all_version
    optional    boolean    query    Whether to query the test plan under all versions by default is false. If the value is true, query the test plan under all versions; if false, query the test plan under the branch specified by branch uri. When branch uri is empty, it defaults to master.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest ShowPlanList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest ShowPlanList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "branch_uri": "value",
    "current_stage": "value",
    "fix_version_ids": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "query_all_version": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest ShowPlanList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  [N].creator.id
    string    ID of the test plan creator
  [N].creator.nick_name
    string    Alias of the test plan creator. This parameter is not returned if the user does not set an alias.
  [N].creator.user_name
    string    Name of the test plan creator
  [N].current_stage
    string    Stage of the current test plan
  [N].design_stage.case_count
    integer    Number of cases
  [N].design_stage.issue_count
    integer    Number of requirements
  [N].design_stage.issue_covered_count
    string    Number of requirements associated with test cases
  [N].end_date
    string    Test plan deadline
  [N].execute_stage.case_pass_rate
    string    Test case pass rate, which is calculated based on test case results
  [N].execute_stage.completed_defect_count
    integer    Number of completed defects
  [N].execute_stage.defect_count
    integer    Number of defects
  [N].execute_stage.executed_case_count
    integer    Number of executed test cases, counted by test case status
  [N].expire_day
    integer    Obtains the expiration time. A positive value indicates that the plan has expired.
  [N].finish_date
    string    Actual completion time of the test plan (Actual completion of the test plan means that all test cases under the test plan are completed.)
  [N].iteration.id
    string    Object ID
  [N].iteration.name
    string    object name
  [N].name
    string    Test plan name
  [N].owner.id
    string    Test plan processor ID
  [N].owner.name
    string    Name of the test plan processor. nickName is returned first. If nickName does not exist, userName is returned.
  [N].owner.nick_name
    string    Alias of the test plan processor. This parameter is not returned if the user does not set an alias.
  [N].owner.user_name
    string    Username of the test plan processor
  [N].plan_id
    string    Test plan ID
  [N].project_id
    string    Project ID
  [N].report_stage.case_complete_rate
    string    Case completion rate, which is calculated by status
  [N].start_date
    string    Test plan start time
```

## Output Examples

### Successful response example (HTTP 201)

```json
"[\n  {\n    \"creator\": {\n      \"id\": \"efdb403066474ab08836b9eeaaa23bca\",\n      \"nick_name\": \"Tester\",\n      \"user_name\": \"Tester\"\n    },\n    \"current_stage\": \"design\",\n    \"design_stage\": {\n      \"case_count\": 2,\n      \"issue_count\": 0,\n      \"issue_covered_count\": \"0\"\n    },\n    \"end_date\": \"2021-07-10\",\n    \"execute_stage\": {\n      \"case_pass_rate\": \"0.00%\",\n      \"completed_defect_count\": 0,\n      \"defect_count\": 0,\n      \"executed_case_count\": 0\n    },\n    \"expire_day\": -4,\n    \"finish_date\": \"2021-07-10\",\n    \"iteration\": {\n      \"id\": \"ID\",\n      \"name\": \"Name\"\n    },\n    \"name\": \"Test\",\n    \"owner\": {\n      \"id\": \"efdb403066474ab08836b9eeaaa23bca\",\n      \"name\": \"Tester\",\n      \"nick_name\": \"Tester\",\n      \"user_name\": \"Tester\"\n    },\n    \"plan_id\": \"c7c2ddf2ea914164ac6ee76bf11a30ea\",\n    \"project_id\": \"9b26f58ec29943f681804a6628779a23\",\n    \"report_stage\": {\n      \"case_complete_rate\": \"100.00%\"\n    },\n    \"start_date\": \"2021-07-10\"\n  }\n]"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
