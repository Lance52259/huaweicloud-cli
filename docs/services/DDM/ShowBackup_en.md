# ShowBackup

View backup details

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/backups/{{backup_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --backup_id
    required    string    path    Buck ID
  --instance_id
    required    string    path    Instance ID
```

## Examples

```bash
hcloud DDM ShowBackup --cli-profile=profileName --project_id=value --backup_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    id
  instance_id
    string    instance id
  instance_name
    string    instance name。
  name
    string    name
  related_data_nodes
    array    related data nodes
  related_data_nodes.instance_id
    string    DN instance id
  related_data_nodes.instance_name
    string    DNinstance name。
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "string",
  "instance_id": "string",
  "instance_name": "string",
  "name": "string",
  "related_data_nodes": [
    {
      "instance_id": "string",
      "instance_name": "string"
    }
  ]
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
