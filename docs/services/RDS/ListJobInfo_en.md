# ListJobInfo

This API is used to obtain information about a task with a specified ID in the task center.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/jobs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --id
    required    string    query    Task ID
```

## Examples

```bash
hcloud RDS ListJobInfo --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job": {
    "created": "2018-08-06T10:41:14+0800",
    "ended": "2018-08-06T16:41:14+0000",
    "entities": {
      "instance": {
        "datastore": {
          "type": "mysql",
          "version": "5.7"
        },
        "endpoint": "192.168.1.203:3306",
        "type": "Single"
      },
      "resource_id": [
        "a48e43ff268f4c0e879652d65e63d0fbin01.vm",
        "a48e43ff268f4c0e879652d65e63d0fbin01.volume"
      ]
    },
    "id": "31b8ae23-c687-4d80-b7b4-42a66c9bb886",
    "instance": {
      "id": "a48e43ff268f4c0e879652d65e63d0fbin01",
      "name": "DO-NOT-TOUCH-mgr2-mysql-single"
    },
    "name": "CreateMysqlSingleHAInstance",
    "process": "",
    "status": "Completed"
  }
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
