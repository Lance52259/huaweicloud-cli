# DebugCase

This API is used to debug a case.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/test-suites/{{test_suite_id}}/tasks/{{task_id}}/cases/{{case_id}}/debug`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --case_id
    required    integer    path    Case ID.
  --task_id
    required    integer    path    Task ID.
  --test_suite_id
    required    integer    path    Test project ID.
  --cluster_id
    required    integer    body    cluster_id
  --cluster_type
    required    string    body    cluster_type
  --status
    required    integer    body    status
  --without_package
    required    integer    body    without_package
  --type
    optional    integer    body    type(0: Transaction;1: Case)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPTS DebugCase --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPTS DebugCase --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cluster_id": 0,
    "cluster_type": "shared-cluster-internet",
    "status": 9,
    "type": 1,
    "without_package": 1
  },
  "path": {
    "case_id": 1,
    "project_id": "value",
    "task_id": 1,
    "test_suite_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPTS DebugCase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "extend": null,
  "message": "success",
  "result": [
    {
      "body": "",
      "errorReason": "",
      "header": {
        "Content-Type": "application/json",
        "Host": "100.93.1.72:8443"
      },
      "name": "Msg-84012",
      "responseTime": 24,
      "result": 1,
      "returnBody": "",
      "returnHeader": {
        "Content-Length": "0",
        "Content-Type": "text/plain; charset=utf-8",
        "Date": "Mon, 19 Sep 2022 07:29:46 GMT"
      },
      "statusCode": "200 OK",
      "url": "GET https://100.93.1.72:8443/goserver/reflect"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
