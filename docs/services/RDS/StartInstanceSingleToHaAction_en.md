# StartInstanceSingleToHaAction

This API is used to change a single DB instance to primary/standby DB instances.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST 04 /v3/{{project_id}}/instances/{{instance_id}}/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS StartInstanceSingleToHaAction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS StartInstanceSingleToHaAction --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "single_to_ha": {
      "ad_domain_info": {
        "domain_admin_account_name": "Administrator",
        "domain_admin_pwd": "password@123"
      },
      "az_code_new_node": "az1",
      "dsspool_id": "f5f84ed7-6f19-4bd4-99d7-b450ad6cc4df",
      "is_auto_pay": "true"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS StartInstanceSingleToHaAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
