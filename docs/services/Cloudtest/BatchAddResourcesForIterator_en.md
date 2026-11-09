# BatchAddResourcesForIterator

Add resources to the iteration

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /GT3KServer/v4/iterators/{{iterator_id}}/testcases/batch-add`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --iterator_id
    required    string    path    Iteration URI
  --add_to_iterator
    optional    boolean    body    Do you want to add requirements to the test plan? (If this parameter is not transferred or is set to true, requirements are added to the test plan. If this parameter is set to false, requirements are not added to the test plan.)
  --all_import
    optional    boolean    body    Select All Cases
  --feature_uri
    optional    string    body    Importing cases by directory
  --invert_simple_resourceinfo_list.[N].owner
    optional    string    body    Resource owner
  --invert_simple_resourceinfo_list.[N].resource_id
    optional    string    body    Resource ID.
  --invert_simple_resourceinfo_list.[N].type
    optional    string    body    Resource type
  --is_all_issues
    optional    string    body    Whether to Select Issues
  --iterator_uri
    optional    string    body    Iteration URI
  --project_uuid
    optional    string    body    Project ID.
  --simple_resourceinfo_list.[N].owner
    optional    string    body    Resource owner
  --simple_resourceinfo_list.[N].resource_id
    optional    string    body    Resource ID.
  --simple_resourceinfo_list.[N].type
    optional    string    body    Resource type
  --type
    optional    integer    body    Resource type, corresponding to serviceType.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest BatchAddResourcesForIterator --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest BatchAddResourcesForIterator --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "add_to_iterator": true,
    "all_import": true,
    "feature_uri": "0fzsjnjum2u",
    "invert_simple_resourceinfo_list": [
      {
        "owner": "sxxx",
        "resource_id": "0fzsjnjum2u",
        "type": "1"
      }
    ],
    "is_all_issues": "1",
    "iterator_uri": "0fzsjnjum2u",
    "project_uuid": "ab7e0beacc35468da8e265b43404296e",
    "simple_resourceinfo_list": [
      {
        "owner": "sxxx",
        "resource_id": "0fzsjnjum2u",
        "type": "1"
      }
    ],
    "type": 0
  },
  "path": {
    "iterator_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest BatchAddResourcesForIterator --cli-profile=profileName --cli-jsonInput=request.json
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
