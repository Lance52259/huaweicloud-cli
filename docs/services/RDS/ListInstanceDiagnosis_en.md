# ListInstanceDiagnosis

query the number of diagnosed instances

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/diagnosis`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine
    required    string    query    engine type
```

## Examples

```bash
hcloud RDS ListInstanceDiagnosis --cli-profile=profileName --project_id=value --engine=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  diagnosis
    array    diagnosis information
  diagnosis.count
    integer    number of instances
  diagnosis.name
    string    diagnosis item
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "diagnosis": [
    {
      "count": 0,
      "name": "string"
    }
  ]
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
