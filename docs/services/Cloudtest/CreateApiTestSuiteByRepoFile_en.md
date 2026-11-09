# CreateApiTestSuiteByRepoFile

Generates an API test suite by importing files from the repository.

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /v1/projects/{{project_id}}/repository/testsuites`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --file_path
    required    string    body    Relative path of the YAML or JSON file in the repository. Only YAML and JSON files of Swagger 2.0 are supported.
  --repository_branch
    required    string    body    Repository branch
  --repository_id
    required    string    body    Repository ID
  --testsuite_name
    required    string    body    Name of the test suite to be generated
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest CreateApiTestSuiteByRepoFile --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest CreateApiTestSuiteByRepoFile --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "file_path": "apitest.yaml",
    "repository_branch": "master",
    "repository_id": "c6e523c5a74c4b73bfa86487b7eaad35",
    "testsuite_name": "test"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest CreateApiTestSuiteByRepoFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  testsuite_id
    string    ID of the generated test suite
  testcase_ids.[N]
    array<string>    List of generated test case IDs
```

## Output Examples

### Successful response example (HTTP 201)

```json
"{\n  \"testsuite_id\": \"\",\n  \"testsuite_ids\": [\"\"]\n}"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APITEST.00000001",
  "error_detail": [
    {
      "aw_name": "getServiceInfo",
      "case_name": "getServiceInfo",
      "fail_content": "getServiceInfo",
      "fail_keys": "The Swagger API or AW does not exist.",
      "fail_source": "Swagger API or AW",
      "stage": "Test procedure"
    }
  ],
  "error_msg": "Error message returned"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
