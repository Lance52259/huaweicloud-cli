# CreateRelationsByOneCase

Add the association between a test case and multiple requirements/defects.

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /testrelation/v4/testcases/{{case_id}}/relations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --case_id
    required    string    path    Testcase uri
  --add_to_iterator
    optional    boolean    body    Whether to add requirements to iteration
  --project_uuid
    optional    string    body    Project UUID
  --relations.[N].association_number
    optional    string    body    Associated resource ID.
  --relations.[N].dr_number
    optional    string    body    requirement id
  --relations.[N].region
    optional    string    body    Logical region. Externally, use the actual region of the public cloud. Internally, use the default value.
  --relations.[N].relate_type
    optional    string    body    Association Type
  --relations.[N].resource_type
    optional    string    body    Resource Type
  --relations.[N].source_system
    optional    string    body    Source System
  --relations.[N].test_case_uri
    optional    string    body    Testcase uri
  --task_uri
    optional    string    body    Testcase suite id
  --tracker_id
    optional    string    body    Work item type ID
  --version_uri
    optional    string    body    Version uri
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest CreateRelationsByOneCase --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest CreateRelationsByOneCase --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "add_to_iterator": true,
    "project_uuid": "223685eqweqwe1112w",
    "relations": [
      {
        "association_number": "223685",
        "dr_number": "3325606",
        "region": "szv",
        "relate_type": "bug/requirement",
        "resource_type": "testcase/testitem",
        "source_system": "vision",
        "test_case_uri": "223685"
      }
    ],
    "task_uri": "59281152185",
    "tracker_id": "1",
    "version_uri": "932opbu6aaf"
  },
  "path": {
    "case_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest CreateRelationsByOneCase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    success|error;
  result.value
    string    ok
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "value": "string"
  },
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
