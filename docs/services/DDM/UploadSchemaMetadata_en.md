# UploadSchemaMetadata

Import the distribution relationship of all logical library physical shards to create a logical library with the same physical shard distribution.

- Service: DDM (DDM)
- API Version: v1
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/schema-metadata`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --compressed_databases_info
    required    string    body    Logic library information
  --dn_instance.[N].admin_password
    required    string    body    instance password
  --dn_instance.[N].admin_user
    required    string    body    instance user
  --dn_instance.[N].dn_instance_id
    required    string    body    instance id
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM UploadSchemaMetadata --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM UploadSchemaMetadata --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "compressed_databases_info": "value",
    "dn_instance": [
      {
        "admin_password": "value",
        "admin_user": "value",
        "dn_instance_id": "value"
      }
    ]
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
hcloud DDM UploadSchemaMetadata --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_id
    string    instance id
  instance_name
    string    instance name
  job_id
    string    job_id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_id": "string",
  "instance_name": "string",
  "job_id": "string"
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
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
