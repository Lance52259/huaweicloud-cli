# ResizeClickHouseFlavor

This API is used to change instance specifications.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/clickhouse/resize-flavor`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --instance_id
    required    string    path    ClickHouse instance ID, which is compliant with the UUID format.
  --delay
    required    boolean    body    Whether to delay the change. The default value is **false**.
  --flavor_ref
    required    string    body    Specification ID. You can obtain the value by calling the API for querying specifications.
    
    Only the specification ID of the corresponding database and instance type can be used.
  --instance_id
    optional    string    body    Instance ID, which is compliant with the UUID format.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ResizeClickHouseFlavor --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ResizeClickHouseFlavor --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "delay": true,
    "flavor_ref": "string",
    "instance_id": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ResizeClickHouseFlavor --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    Request result.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "3077fd46-2924-4513-ae07-82bac7886a9c"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
