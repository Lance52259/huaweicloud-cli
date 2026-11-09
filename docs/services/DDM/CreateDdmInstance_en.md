# CreateDdmInstance

Purchase and create DDM instance

- Service: DDM (DDM)
- API Version: v1
- Request: `POST /v3/{{project_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM CreateDdmInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM CreateDdmInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "admin_user_name": "string",
    "admin_user_password": "string",
    "available_zones": [
      {}
    ],
    "charge_info": {
      "charge_mode": "string",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 0,
      "period_type": "string"
    },
    "engine_version": "string",
    "enterprise_project_id": "string",
    "flavor_ref": "string",
    "name": "string",
    "node_num": 0,
    "param_group_id": "string",
    "security_group_id": "string",
    "subnet_id": "string",
    "time_zone": "string",
    "vpc_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDM CreateDdmInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  id
    string    instance id
  job_id
    string    job id
  order_id
    string    order id
```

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
