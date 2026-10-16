# StartInstanceSlaveDrAction

This API is used to configure DR for a DR instance when establishing a cross-cloud DR relationship.


- Service: RDS (RDS)
- API Version: v3
- Request: `POST 06 /v3/{{project_id}}/instances/{{instance_id}}/action`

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
  --build_slave_dr_relation.target_instance_id
    required    string    body    ID of the primary DB instance
  --build_slave_dr_relation.target_ip
    required    string    body    Data VIP of the primary DB instance
  --build_slave_dr_relation.target_project_id
    required    string    body    Project ID of the tenant to which the primary DB instance belongs
  --build_slave_dr_relation.target_region
    required    string    body    ID of the region where the primary DB instance resides
```

## Examples

1. Run `hcloud RDS StartInstanceSlaveDrAction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS StartInstanceSlaveDrAction --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "build_slave_dr_relation": {
      "target_instance_id": "value",
      "target_ip": "value",
      "target_project_id": "value",
      "target_region": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS StartInstanceSlaveDrAction --cli-profile=profileName --cli-jsonInput=request.json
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
