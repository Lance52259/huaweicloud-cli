# BatchDeleteTestCases

Deleting Cases in Batches

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `DELETE /GT3KServer/v4/testcases/batch-delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --is_async
    optional    boolean    query    Asynchronous or not
  --case_ids.[N]
    required    array<string>    body    Case ID list.
  --project_uuid
    optional    string    body    Project ID.
  --version_uri
    optional    string    body    branch uri
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest BatchDeleteTestCases --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest BatchDeleteTestCases --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "case_ids": [
      {}
    ],
    "project_uuid": "ab7e0beacc35468da8e265b43404296e",
    "version_uri": "001rv8jtamo2"
  },
  "query": {
    "is_async": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest BatchDeleteTestCases --cli-profile=profileName --cli-jsonInput=request.json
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
### Error response example (HTTP 400)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "code": "string",
  "reason": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
