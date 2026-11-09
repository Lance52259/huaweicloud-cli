# UpdateReadAndWriteStrategy

This API is used to modify the read policy of the DB instance associated with a DDM instance.

- Service: DDM (DDM)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}/action/read-write-strategy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
  --read_weight
    required    object    body    Read weights of the primary DB instance and its read replicas.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM UpdateReadAndWriteStrategy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM UpdateReadAndWriteStrategy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "read_weight": {}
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
hcloud DDM UpdateReadAndWriteStrategy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_id
    string    DDM instance ID.
  success
    boolean    Whether the operation is successful.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_id": "175f5aff-xxxx-xxxx-xxxx-d0858982bbec",
  "success": true
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
