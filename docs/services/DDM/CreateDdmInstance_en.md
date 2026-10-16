# CreateDdmInstance

Purchase and create DDM instance

- Service: DDM (DDM)
- API Version: v1
- Request: `POST /v3/{{project_id}}/instances`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --available_zones.[N]
    required    array<string>    body    available zones
  --engine_version
    required    string    body    engine version
  --flavor_ref
    required    string    body    flavor ref
  --name
    required    string    body    instance name。
  --node_num
    required    integer    body    node num
  --security_group_id
    required    string    body    security group id
  --subnet_id
    required    string    body    subnet id
  --vpc_id
    required    string    body    vpc id
  --admin_user_name
    optional    string    body    admin user name
  --admin_user_password
    optional    string    body    admin user password
  --charge_info.charge_mode
    optional    string    body    charge mode
  --charge_info.is_auto_pay
    optional    boolean    body    is auto pay
  --charge_info.is_auto_renew
    optional    boolean    body    is auto renew
  --charge_info.period_num
    optional    integer    body    period num
  --charge_info.period_type
    optional    string    body    period type
  --enterprise_project_id
    optional    string    body    enterprise project id
  --param_group_id
    optional    string    body    param group id
  --time_zone
    optional    string    body    tiem zone。
```

## Examples

1. Run `hcloud DDM CreateDdmInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM CreateDdmInstance --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "admin_user_name": "value",
    "admin_user_password": "value",
    "available_zones": [
      {}
    ],
    "charge_info": {
      "charge_mode": "value",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 1,
      "period_type": "value"
    },
    "engine_version": "value",
    "enterprise_project_id": "value",
    "flavor_ref": "value",
    "name": "value",
    "node_num": 1,
    "param_group_id": "value",
    "security_group_id": "value",
    "subnet_id": "value",
    "time_zone": "value",
    "vpc_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DDM CreateDdmInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "id": "e90bc6739a3c4666a577c3fa1524dac2in09",
  "job_id": "1eb697c0-1842-43a3-8671-f562d0385cb9"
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
