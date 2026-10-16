# ListRetainBackups

Querying Retained Backups of a Deleted Instance

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/retain-backups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Description**：
    
    Instance ID. This parameter is the unique identifier of an instance.
    
    **Constraints**：
    
    N/A
    
    **Value range**：
    
    Can only contain letters and digits, with a length of 36 characters.
    
    **Default value**：
    
    N/A
  --limit
    optional    integer    query    **Description**
    
    Number of records to query.
    
    **Constraints**
    
    Cannot be negative.
    
    **Value range**
    
    Minimum value: 1; maximum value: 100.
    
    **Default value**
    
    10
  --offset
    optional    integer    query    **Description**
    
    Index position, offset.
    
    **Constraints**
    
    Start the query from the data record after the offset. The default value is 0 (indicating that the query starts from the first data record). The value must be a number and cannot be negative.
    
    **Value range**
    
    Integer greater than or equal to 0.
    
    **Default value**
    
    0
```

## Examples

```bash
hcloud RDS ListRetainBackups --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n    \"total\": 2,\n    \"data\": [\n        {\n            \"id\": \"64b7acdf11fe446ab5fafe53a9ad3b73br01\",\n            \"name\": \"backup-bc91\",\n            \"type\": \"Snapshot\",\n            \"size\": 0,\n            \"describe\": \"Retain by Backup Retain Policy. \",\n            \"tde\": false,\n            \"begin_time\": 1774505020714,\n            \"end_time\": 1774505440052,\n            \"backup_method\": \"Physics\"\n        },\n        {\n            \"id\": \"dd9180f0070a42a9b76fbd4bcae537bcbr01\",\n            \"name\": \"backup-e786\",\n            \"type\": \"Snapshot\",\n            \"size\": 0,\n            \"describe\": \"Retain by Backup Retain Policy. \",\n            \"tde\": false,\n            \"begin_time\": 1774505768760,\n            \"end_time\": 1774505930422,\n            \"backup_method\": \"Physics\"\n        }\n}"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
