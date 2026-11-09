# DeleteRelationsByOneCase

Delete the association between a test case and multiple requirements/defects.

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `DELETE /testrelation/v4/testcases/{{case_id}}/relations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --case_id
    required    string    path    Testcase id
  --project_uuid
    optional    string    body    Project id
  --relate_type
    optional    string    body    Association Type
  --version_uri
    optional    string    body    Version uri
  --work_item_ids.[N]
    optional    array<string>    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest DeleteRelationsByOneCase --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest DeleteRelationsByOneCase --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "project_uuid": "223685eqweqwe1112w",
    "relate_type": "bug/requirement",
    "version_uri": "932opbu6aaf",
    "work_item_ids": [
      {}
    ]
  },
  "path": {
    "case_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest DeleteRelationsByOneCase --cli-profile=profileName --cli-jsonInput=request.json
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
