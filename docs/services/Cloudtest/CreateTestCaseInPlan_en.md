# CreateTestCaseInPlan

Adds test cases in batches to a plan.

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /v1/projects/{{project_id}}/plans/{{plan_id}}/testcases/batch-add`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --plan_id
    required    string    path    Unique ID of a plan. The value contains 11 to 34 characters.
  --service_id
    required    integer    body    Service ID returned by the API for registering a test service
  --testcase_id_list.[N]
    required    array<string>    body    Number of cases contained in the plan. The array length is less than 50. Only one test type can be contained.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest CreateTestCaseInPlan --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest CreateTestCaseInPlan --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "service_id": 13,
    "testcase_id_list": [
      {}
    ]
  },
  "path": {
    "plan_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest CreateTestCaseInPlan --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
