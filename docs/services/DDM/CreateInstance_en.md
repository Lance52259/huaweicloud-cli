# CreateInstance

This API is used to create a DDM instance.

DDM runs in VPCs. Before applying for a DDM instance, ensure that there is a VPC available and a subnet and security group have been configured for it.

- Service: DDM (DDM)
- API Version: v1
- Request: `POST /v1/{{project_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance.available_zones.[N]
    required    array<string>    body    AZ code The value cannot be empty.
  --instance.engine_id
    required    string    body    Engine ID.
  --instance.flavor_id
    required    string    body    Class ID.
  --instance.name
    required    string    body    Name of a DDM instance, which:
    - Information about yearly/monthly instances
    - Must start with a letter.
    - Can contain only letters, digits, and hyphens (_).
  --instance.node_num
    required    integer    body    Number of nodes.
  --instance.security_group_id
    required    string    body    Security group ID.
  --instance.subnet_id
    required    string    body    Subnet ID.
  --instance.vpc_id
    required    string    body    VPC ID.
  --extend_param.charge_mode
    optional    string    body    Billing mode. The value can be:
    - prePaid: indicates the prepayment method; in other words, yearly/monthly instances can be created.
    - postPaid: indicates the post-payment method.
    Default value: postPaid
  --extend_param.is_auto_pay
    optional    string    body    Whether the order is paid from the customer's account balance. The value can be:
    - "true": indicates that the order is automatically paid from the customer's account balance. 
    - "false": indicates that the order needs to be paid manually.
    This parameter is available if charge_mode is set to prePaid. The order needs to be paid manually by default if no value is specified.
  --extend_param.is_auto_renew
    optional    string    body    Whether the instance is automatically renewed when it expires. The value can be:
    - "true": indicates that the instance is automatically renewed when it expires.
    - "false": indicates that the instance is not automatically renewed when it expires. 
    This parameter is valid when charge_mode is set to prePaid. The instance is not automatically renewed by default if no value is specified.
  --extend_param.period_num
    optional    integer    body    Subscription duration.
    - If period_type is set to month, the value ranges from 1 to 9. 
    - If period_type is set to year, the value is 1. 
    This parameter is valid and mandatory if charge_mode is set to prePaid.
  --extend_param.period_type
    optional    string    body    Subscription period. The value can be:
    - month: indicates that the subscription time unit is month.
    - year: indicates that the subscription time unit is year.
    This parameter is valid and mandatory if charge_mode is set to prePaid.
  --instance.admin_user_name
    optional    string    body    Username of the administrator. The username: 
    - Can include 1 to 32 characters. 
    - Must start with a letter.
    - Can contain only letters, digits, and underscores (_).
  --instance.admin_user_password
    optional    string    body    Password of the administrator. The password:
    - Can include 8 to 32 characters.
    - Must be a combination of uppercase letters, lowercase letters, digits, and the following special characters: ~!@#%^*-_=+? 
    Enter a strong password to improve security, preventing security risks such as brute force cracking.
  --instance.enterprise_project_id
    optional    string    body    Enterprise project ID.
  --instance.param_group_id
    optional    string    body    Parameter group ID.
  --instance.time_zone
    optional    string    body    Time zone The default value is UTC. The value can be: "UTC", "UTC-12:00", "UTC-11:00", "UTC-10:00", or "UTC-09:00", "UTC-08:00", "UTC-07:00", "UTC-06:00", "UTC-05:00", "UTC-04:00", "UTC-03:00", "UTC-02:00", "UTC-01:00", "UTC+01:00", "UTC+02:00", "UTC+03:00", "UTC+04:00", "UTC+05:00", "UTC+06:00", "UTC+07:00", "UTC+08:00", "UTC+09:00", "UTC+10:00", "UTC+11:00", "UTC+12:00"
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM CreateInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM CreateInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "extend_param": {
      "charge_mode": "prePaid",
      "is_auto_pay": "true",
      "is_auto_renew": "true",
      "period_num": 1,
      "period_type": "month"
    },
    "instance": {
      "admin_user_name": "root",
      "admin_user_password": "xxx",
      "available_zones": [
        {}
      ],
      "engine_id": "2325a707-0361-8be6-dd01-13474bbac437",
      "enterprise_project_id": "0",
      "flavor_id": "8f2e696c-a9c1-30bd-af90-25522bc67606",
      "name": "ddm-test-001",
      "node_num": 4,
      "param_group_id": "035b70ed-319b-4086-9fd7-xxxxxxxx",
      "security_group_id": "035b70ed-319b-4086-9fd7-62a2e8548b2e",
      "subnet_id": "f942f970-1a02-4eee-8927-xxxxxxxx",
      "time_zone": "UTC+08:00",
      "vpc_id": "e1d886ec-cfe7-4cd4-b748-fc55a10b4172"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDM CreateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    DDM instance ID This parameter is returned only when a pay-per-use instance is created.
  job_id
    string    Job ID. This parameter is returned only when a pay-per-use instance is created.
  order_id
    string    Order ID. This parameter is returned only when a yearly/monthly instance is created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": null,
  "order_id": "CS1810251738L8VVD"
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
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
