# CreateClickHouseInstance

This API is used to create an instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/clickhouse`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --instance_id
    required    string    path    TaurusDB instance ID, which is compliant with the UUID format.
  --az_code
    required    string    body    AZ code.
    
    If **mode** is set to **Ha**, enter multiple AZs and separate them with commas (,), for example, **cn-southwest-244b,cn-southwest-244a**.
  --az_mode
    required    string    body    AZ type.
    Value:
    - **single**: single AZ
    - **double**: multiple AZs
  --db_root_pwd
    required    string    body    Password of user **root**. The value must:
    - Consist of 8 to 32 characters.
    - Contain at least three types of the following characters: uppercase letters, lowercase letters, digits, and special characters ~!@#/%^*-_=+?,
  --engine.type
    required    string    body    DB engine type. Only **click-house** is supported.
  --engine.version
    required    string    body    Database version. You can obtain the value by calling the API for querying HTAP engine information.
    The value is a one-number major version.
  --flavor_id
    required    string    body    Node specification ID. You can obtain the value by calling the API for querying specifications of an HTAP instance.
  --ha.mode
    required    string    body    Deployment mode.
    Value:
    - **Single**: single-node
    - **Ha**: primary/standby
  --name
    required    string    body    ClickHouse instance name. The value:
    - Consists of 4 to 64 characters.
    - Must start with a letter and can contain letters, digits, hyphens (-), and underscores (_).
    - Cannot contain other special characters.
  --tags_info.sys_tags.[N].key
    required    string    body    Tag key.
  --tags_info.sys_tags.[N].value
    required    string    body    Tag value.
  --volume.capacity_in_gb
    required    integer    body    Storage space. Value range: 50 GB to 32,000 GB.
  --volume.io_type
    required    string    body    Disk I/O type.
    Value:
    - **SSD**: ultra-high I/O
    **ESSD**: extreme SSD
  --pay_info.is_auto_renew
    optional    integer    body    Whether to automatically renew the yearly/monthly subscription.
    Value:
    - **1**: auto-renewal enabled
    - **0**: auto-renewal disabled
  --pay_info.order_id
    optional    string    body    Yearly/Monthly order ID.
  --pay_info.pay_model
    optional    string    body    Billing mode. The default value is **0**.
    Value:
    - **0**: pay-per-use
    - **1**: yearly/monthly
  --pay_info.period
    optional    integer    body    Yearly/Monthly subscription period.
  --pay_info.period_type
    optional    integer    body    Subscription period type.
    Value:
    - **2**: monthly
    - **3**: yearly
  --time_zone
    optional    string    body    Time zone. The default value is the time zone of the TaurusDB instance.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB CreateClickHouseInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CreateClickHouseInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "az_code": "string",
    "az_mode": "string",
    "db_root_pwd": "string",
    "engine": {
      "type": "string",
      "version": "string"
    },
    "flavor_id": "string",
    "ha": {
      "mode": "string"
    },
    "name": "string",
    "pay_info": {
      "is_auto_renew": 0,
      "order_id": "string",
      "pay_model": "string",
      "period": 0,
      "period_type": 0
    },
    "tags_info": {
      "sys_tags": [
        {
          "key": "string",
          "value": "string"
        }
      ]
    },
    "time_zone": "string",
    "volume": {
      "capacity_in_gb": 0,
      "io_type": "string"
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
hcloud GaussDB CreateClickHouseInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  instance.id
    string    Instance ID.
  instance.az_code
    string    AZ.
  instance.az_mode
    string    AZ type.
    Value:
    - **single**: single AZ
    - **double**: multiple AZs
  instance.name
    string    Instance name.
  instance.engine.type
    string    DB engine type. Only **click-house** is supported.
  instance.engine.version
    string    Database version. You can obtain the value by calling the API for querying HTAP engine information.
    The value is a one-number major version.
  instance.vpc_id
    string    VPC ID.
  instance.security_group_id
    string    Security group ID.
  instance.subnet_id
    string    Subnet ID.
  instance.db_user
    string    Database user.
  instance.port
    integer    Database port. Value range: 0–65535.
  instance.ha_mode
    string    Deployment mode.
    Value:
    - **Single**: single-node
    - **Ha**: primary/standby
  instance.pay_info.pay_model
    string    Billing mode. The default value is **0**.
    Value:
    - **0**: pay-per-use
    - **1**: yearly/monthly
  instance.pay_info.order_id
    string    Yearly/Monthly order ID.
  instance.pay_info.period
    string    Yearly/Monthly subscription period.
  instance.pay_info.period_type
    string    Subscription period type.
    Value:
    - **2**: monthly
    - **3**: yearly
  instance.pay_info.is_auto_renew
    string    Whether to automatically renew the yearly/monthly subscription.
    Value:
    - **1**: auto-renewal enabled
    - **0**: auto-renewal disabled
  instance.ssl_option
    boolean    Whether to enable SSL.
  instance.status
    string    Instance status.
    Value:
    - **creating**
    - **normal**
    - **abnormal**
    - **createfailed**
    - **deleted**
  instance.region
    string    Region where the instance is deployed.
  instance.tags_info.tags.[N].key
    string    Tag key.
  instance.tags_info.tags.[N].value
    string    Tag value.
  instance.tags_info.sys_tags.[N].key
    string    Tag key.
  instance.tags_info.sys_tags.[N].value
    string    Tag value.
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 202)

```json
"{\n    \"instance\": {\n        \"id\": \"2cdec02d8c4a4c88aecae08684dd8076in16\",\n        \"az_code\": \"cn-southwest-244a\",\n        \"az_mode\": \"double\",\n        \"name\": \"htap-cfd5\",\n        \"engine\": {\n            \"type\": \"click-house\",\n            \"version\": \"1\"\n        },\n        \"vpc_id\": \"467f1291-994f-4d3a-9db6-d4c563218df5\",\n        \"security_group_id\": \"3dc780b1-9d92-4850-9b98-be248e1b5962\",\n        \"subnet_id\": \"d99cd68c-0067-436d-869e-d32e902d0074\",\n        \"db_user\": \"root\",\n        \"port\": null,\n        \"ha_mode\": \"Single\"\n        \"pay_info\": {\n            \"pay_model\": \"0\",\n            \"order_id\": null,\n            \"period\": null,\n            \"period_type\": null,\n            \"is_auto_renew\": null,\n        },\n        \"ssl_option\": false,      \n        \"status\": \"creating\",\n        \"region\": \"cn-southwest-244\",\n        \"tags_info\": {\n            \"tags\": [],\n            \"sys_tags\": [\n                {\n                    \"key\": \"_sys_enterprise_project_id\",\n                    \"value\": \"0\"\n                }\n            ]\n        }\n    },\n    \"job_id\": \"76078f0b-5162-45c8-b95f-4c1afd37536c\",\n}"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
