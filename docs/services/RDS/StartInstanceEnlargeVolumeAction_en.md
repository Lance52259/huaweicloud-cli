# StartInstanceEnlargeVolumeAction

This API is used to scale up storage space of a DB instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST 02 /v3/{{project_id}}/instances/{{instance_id}}/action`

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
  --enlarge_volume.size
    required    integer    body    A DB instance can be scaled up only by an integer multiple of 10 GB. Value range: 40 GB to 4,000 GB
     - If you want to create a MySQL DB instance that supports storage from 11 GB to 10,000 GB, contact customer service to apply for the required permissions.
     - If you want to create a PostgreSQL DB instance that supports storage from 40 GB to 15,000 GB, contact customer service to apply for the required permissions.
  --enlarge_volume.is_auto_pay
    optional    boolean    body    Whether the order will be automatically paid when the specifications of a yearly/monthly instance are changed.
     - **true**: indicates the order will be automatically paid.
     - **false**: indicates the order will be manually paid. The default value is **false**.
```

## Examples

1. Run `hcloud RDS StartInstanceEnlargeVolumeAction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS StartInstanceEnlargeVolumeAction --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "enlarge_volume": {
      "is_auto_pay": true,
      "size": 1
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS StartInstanceEnlargeVolumeAction --cli-profile=profileName --cli-jsonInput=request.json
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
