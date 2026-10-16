# StartResizeFlavorAction

This API is used to change DB instance specifications.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST 01 /v3/{{project_id}}/instances/{{instance_id}}/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --resize_flavor.spec_code
    required    string    body    Resource specification code. Use **rds.mysql.m1.xlarge** as an example. **rds** indicates RDS, **mysql** indicates the DB engine, and **m1.xlarge** indicates the performance specification (large-memory). The parameter containing **rr** indicates read replicas. The parameter not containing **rr** indicates single or primary/standby DB instances.
  --resize_flavor.is_auto_pay
    optional    boolean    body    Whether the order will be automatically paid when the specifications of a yearly/monthly instance are changed.
     - **true**: indicates the order will be automatically paid.
     - **false**: indicates the order will be manually paid. The default value is **false**.
  --resize_flavor.is_delay
    optional    boolean    body    Whether to delay the change instance specification until the maintenance window.
     Value range:
     - **true**: Delay the change. The instance specification will be change during the specified maintenance window.
     - **false**: Change the instance specification immediately (default value).
```

## Examples

1. Run `hcloud RDS StartResizeFlavorAction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS StartResizeFlavorAction --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "resize_flavor": {
      "is_auto_pay": true,
      "is_delay": true,
      "spec_code": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS StartResizeFlavorAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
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
