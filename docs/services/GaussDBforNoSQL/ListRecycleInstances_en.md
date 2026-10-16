# ListRecycleInstances

This API is used to query all instances in the recycle bin.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/recycle-instances`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Definition**
    Maximum records to be queried
    **Constraints**
    N/A
    **Range**
    1–100
    **Default Value**
    100
  --offset
    optional    integer    query    **Definition**
    Index offset
    Index offset. The query starts from the next piece of data indexed by this parameter.
    **Constraints**
    The value must be greater than or equal to 0.
    **Range**
    N/A
    **Default Value**
    0: The query starts from the first piece of data.
```

## Examples

```bash
hcloud GaussDBforNoSQL ListRecycleInstances --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "backup_id": "bf9ee62a7f7044c583c6765c916c36edbr02",
      "charge_mode": "postPaid",
      "created_at": "2022-01-01T10:00:00",
      "datastore": {
        "type": "cassandra",
        "version": "3.11"
      },
      "deleted_at": "2022-02-01T11:00:00",
      "enterprise_project_id": "0",
      "id": "07fc12a8e0e94df7a3fcf53d0b5e1605in02",
      "mode": "Cluster",
      "name": "test",
      "retained_until": "2022-02-02T11:00:00"
    }
  ],
  "total_count": 1
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
