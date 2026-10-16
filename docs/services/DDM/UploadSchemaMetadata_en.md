# UploadSchemaMetadata

Import the distribution relationship of all logical library physical shards to create a logical library with the same physical shard distribution.

- Service: DDM (DDM)
- API Version: v1
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/schema-metadata`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DDM UploadSchemaMetadata --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM UploadSchemaMetadata --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud DDM UploadSchemaMetadata --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
