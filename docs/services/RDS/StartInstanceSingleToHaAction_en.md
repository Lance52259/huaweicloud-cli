# StartInstanceSingleToHaAction

This API is used to change a single DB instance to primary/standby DB instances.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST 04 /v3/{{project_id}}/instances/{{instance_id}}/action`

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
  --single_to_ha.az_code_new_node
    required    string    body    AZ code
  --single_to_ha.ad_domain_info.domain_admin_account_name
    optional    string    body    Name of the domain administrator account
  --single_to_ha.ad_domain_info.domain_admin_pwd
    optional    string    body    Password of the domain administrator
  --single_to_ha.dsspool_id
    optional    string    body    DSS pool ID of DeC users. The DSS pool configured for each AZ is different. The DSS pool ID of the DB instance node is used only for DeC users during the creation.
  --single_to_ha.is_auto_pay
    optional    boolean    body    Whether the order will be automatically paid. This parameter can be specified only when the instance type is changed from single to primary/standby.
     - **true**: indicates the order will be automatically paid.
     - **false**: indicates the order will be manually paid. The default value is **false**.
```

## Examples

1. Run `hcloud RDS StartInstanceSingleToHaAction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS StartInstanceSingleToHaAction --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "single_to_ha": {
      "ad_domain_info": {
        "domain_admin_account_name": "value",
        "domain_admin_pwd": "value"
      },
      "az_code_new_node": "value",
      "dsspool_id": "value",
      "is_auto_pay": true
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS StartInstanceSingleToHaAction --cli-profile=profileName --cli-jsonInput=request.json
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
