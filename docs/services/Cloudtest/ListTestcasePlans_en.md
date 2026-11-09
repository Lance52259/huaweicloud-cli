# ListTestcasePlans

Query the test plan corresponding to the testcase based on the test case URI or case number.

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /v4/{{project_uuid}}/branch/{{branch_uri}}/testcases/plans`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --branch_uri
    required    string    path    Branch URI
  --project_uuid
    required    string    path    Project id
  --case_number_list.[N]
    optional    array<string>    body    Test cases number to be queried (URI or case number is sufficient)
  --case_uri_list.[N]
    optional    array<string>    body    Test cases uri to be queried (URI or case number is sufficient)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest ListTestcasePlans --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest ListTestcasePlans --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "case_number_list": [
      {}
    ],
    "case_uri_list": [
      {}
    ]
  },
  "path": {
    "branch_uri": "value",
    "project_uuid": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest ListTestcasePlans --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    success|error
  result.total
    integer    If the number of start records is greater than the total number of records, the value is 0. This parameter is valid only for pagination requests
  result.value.[N].testcase_uri
    string    Test Case URI
  result.value.[N].testcase_number
    string    Test Case Number
  result.value.[N].plans.[N].uri
    string    Test plan URI
  result.value.[N].plans.[N].name
    string    Test plan name
  result.reason
    string    Business failure message. This parameter is valid only for internal interfaces
  error.code
    string    Error code of a service failure.
  error.reason
    string    Business failure message
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "result": {
    "reason": "string",
    "total": 0,
    "value": [
      {
        "plans": {
          "name": "Sample test plan",
          "uri": "v92s00010a8m3mis"
        },
        "testcase_number": "101",
        "testcase_uri": "v92s00010a8m2ieg"
      }
    ]
  },
  "status": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
