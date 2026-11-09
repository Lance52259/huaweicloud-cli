# CreateStarrocksInstance

This API is used to create a StarRocks instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/starrocks`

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
  --az_mode
    required    string    body    AZ type.
    Only **single** is supported.
  --be_count
    required    integer    body    Number of backend nodes.
    - For a single-node instance, the value is fixed to **1**.
    - For a cluster instance, the value ranges from 3 to 10.
  --be_flavor_id
    required    string    body    Specification ID of the backend node. You can use the value of **id** in the response to querying HTAP specifications.
  --be_volume.capacity_in_gb
    required    integer    body    Storage space, in GB.
    Increment: 10 GB.
  --be_volume.io_type
    required    string    body    Storage type. The value can be obtained from the response to querying HTAP engine resources.
  --db_root_pwd
    required    string    body    Database password.
    
    The password consists of 8 to 32 characters and contains at least three types of the following: uppercase letters, lowercase letters, digits, and special characters (~!@#$%^*-_=+?,()&|.). You are advised to enter a strong password to improve security and prevent security risks such as brute force cracking. If you enter a weak password, the system automatically determines that the password is invalid.
  --engine.type
    required    string    body    Engine type. Only StarRocks is supported.
  --engine.version
    required    string    body    Major version number of the engine.
  --fe_count
    required    integer    body    Number of frontend nodes.
    - For a single-node instance, the value is fixed to **1**.
    - For a cluster instance, the value ranges from 3 to 10.
  --fe_flavor_id
    required    string    body    Specification ID of the frontend node. You can use the value of **id** in the response to querying HTAP specifications.
  --fe_volume.capacity_in_gb
    required    integer    body    Storage space, in GB.
    Increment: 10 GB.
  --fe_volume.io_type
    required    string    body    Storage type. The value can be obtained from the response to querying HTAP engine resources.
  --ha.mode
    required    string    body    Deployment mode.
  --name
    required    string    body    Instance name. Instances of the same type can have the same name under the same tenant.
    
    The name must start with a letter and consist of 4 to 64 characters. Only letters (case-sensitive), digits, hyphens (-), and underscores (_) are allowed.
  --tags_info.sys_tags.[N].key
    required    string    body    Tag key.
  --tags_info.sys_tags.[N].value
    required    string    body    Tag value.
  --pay_info.is_auto_renew
    optional    string    body    Whether to automatically renew the yearly/monthly subscription. This parameter is mandatory for yearly/monthly billing.
    Value:
    - **1**: auto-renewal enabled
    - **0**: auto-renewal disabled
  --pay_info.pay_model
    optional    string    body    Billing mode. The default value is **0**. This parameter is mandatory for yearly/monthly billing.
    Value:
    - **0**: pay-per-use
    - **1**: yearly/monthly
  --pay_info.period
    optional    string    body    Yearly/Monthly subscription period. This parameter is mandatory for yearly/monthly billing.
  --pay_info.period_type
    optional    string    body    Subscription period type. This parameter is mandatory for yearly/monthly billing.
    Value:
    - **2**: monthly
    - **3**: yearly
  --region_code
    optional    string    body    AZ. This parameter is mandatory for yearly/monthly billing.
  --security_group_id
    optional    string    body    Security group ID. By default, the value is the same as the ID of the security group associated with the TaurusDB instance.
  --time_zone
    optional    string    body    Time zone. The default time zone is UTC+08:00.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB CreateStarrocksInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CreateStarrocksInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "az_code": "cn-southwest-244c",
    "az_mode": "single",
    "be_count": 1,
    "be_flavor_id": "b44cfde6-d250-313c-8d7a-cd216f071658",
    "be_volume": {
      "capacity_in_gb": 0,
      "io_type": "string"
    },
    "db_root_pwd": "Test@123!",
    "engine": {
      "type": "star-rocks",
      "version": 1
    },
    "fe_count": 1,
    "fe_flavor_id": "b44cfde6-d250-313c-8d7a-cd216f071658",
    "fe_volume": {
      "capacity_in_gb": 50,
      "io_type": "SSD"
    },
    "ha": {
      "mode": "Single"
    },
    "name": "htap-eca5",
    "pay_info": {
      "is_auto_renew": "string",
      "pay_model": "string",
      "period": "string",
      "period_type": "string"
    },
    "region_code": "string",
    "security_group_id": "f8c849b1-56c1-4aab-a455-f4748df71ff1",
    "tags_info": {
      "sys_tags": [
        {
          "key": "_sys_enterprise_project_id",
          "value": 0
        }
      ]
    },
    "time_zone": "UTC+08:00"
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
hcloud GaussDB CreateStarrocksInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  instance.id
    string    StarRocks instance ID, which is compliant with the UUID format.
  instance.az_code
    string    AZ code.
  instance.az_mode
    string    AZ type.
    
    Value:
    
    **single**: single AZ
    
    **multi**: multiple AZs
  instance.name
    string    Instance name.
  instance.engine.type
    string    Engine type.
  instance.engine.version
    string    Major version number of the engine.
  instance.vpc_id
    string    VPC ID.
  instance.security_group_id
    string    Security group ID.
  instance.sub_net_id
    string    Subnet ID.
  instance.db_user
    string    Database user. The default user is **root**.
  instance.port
    integer    Database port. The default value is **3306**.
  instance.ha_mode
    string    Deployment mode.
  instance.pay_info.pay_model
    string    Billing mode.
    - **0**: pay-per-use
    - **1**: yearly/monthly
    
    StarRocks instances support only pay-per-use billing. The default value is **0**.
  instance.pay_info.order_id
    string    Yearly/Monthly order ID.
  instance.pay_info.period
    string    Yearly/Monthly subscription period.
  instance.pay_info.period_type
    string    Subscription period type.
  instance.pay_info.is_auto_renew
    string    Whether to automatically renew the yearly/monthly subscription.
  instance.enable_ssl
    boolean    Whether SSL is enabled.
  instance.status
    string    Instance status.
  instance.region
    string    Region where an instance is deployed.
  instance.tags_info.tags.[N].key
    string    Tag key.
  instance.tags_info.tags.[N].value
    string    Tag value.
  instance.tags_info.sys_tags.[N].key
    string    Tag key.
  instance.tags_info.sys_tags.[N].value
    string    Tag value.
  job_id
    string    Workflow ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "instance": {
    "az_code": "cn-southwest-244b",
    "az_mode": "single",
    "db_user": "root",
    "enable_ssl": false,
    "engine": {
      "type": "star-rocks",
      "version": "3.1"
    },
    "ha_mode": "Single",
    "id": "590031445ef845bb912d7fc8243db80cin17",
    "name": "htap-ff64",
    "pay_info": {
      "is_auto_renew": null,
      "order_id": null,
      "pay_model": "0",
      "period": null,
      "period_type": null
    },
    "port": 3306,
    "region": "cn-southwest-244",
    "security_group_id": "967a0ac2-3cae-4e57-a49a-d0f6ff07dcc1",
    "status": "creating",
    "sub_net_id": "2ce0bc80-bfc5-4d5e-9b78-a7f91572e03b",
    "tags_info": {
      "sys_tags": [
        {
          "key": "_sys_enterprise_project_id",
          "value": "0"
        }
      ],
      "tags": []
    },
    "vpc_id": "d5a1a29b-1476-490f-9682-c1a59593e7b0"
  },
  "job_id": "cf0b7506-1505-450f-9d95-ce9d93b6b5c3"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200082",
  "error_msg": "The available IP addresses in the selected subnet are insufficient."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200082",
  "error_msg": "The available IP addresses in the selected subnet are insufficient."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
