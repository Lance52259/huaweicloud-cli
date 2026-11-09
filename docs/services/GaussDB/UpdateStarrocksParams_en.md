# UpdateStarrocksParams

This API is used to modify parameters by node type.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/starrocks/configurations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**. Value:
    - **en-us**
    - **zh-cn**
  --instance_id
    required    string    path    Instance ID, which is compliant with the UUID format.
  --node_type
    required    string    body    Node type. Value:
    - **be**
    - **fe**
  --parameter_values.{*}
    required    string    body    Mapping between parameter names and parameter values. You can specify parameter values based on the default parameter template. If this parameter is not specified, the original parameter information is retained.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB UpdateStarrocksParams --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpdateStarrocksParams --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "node_type": "string",
    "parameter_values": {
      "{*}": "value"
    }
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
hcloud GaussDB UpdateStarrocksParams --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the task for modifying parameters of a specified instance.
  restart_required
    boolean    Whether a reboot is required.
    **true**: yes
    **false**: no
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "aacd2f81-3fcb-427b-a52e-142639c6d1b9",
  "restart_required": false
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
