# CreateSupabaseApplication

Create a Supabase application. Two paths are supported:
1) Create a managed PostgreSQL instance at the same time (manage_type=newly_instance);
2) Associate an existing PostgreSQL instance (manage_type=existed_instance).
Asynchronous API, returns job_id (postPaid) or order_id (prePaid).

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/ai-application/supabases`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Client-Token
    optional    string    header    Request idempotency identifier. 32-bit UUID format, unique within 72 hours.
  --X-Language
    optional    string    header    Language
  --availability_zone
    required    string    body    Availability zone ID. Single mode uses one availability zone.
  --basic_config.region
    required    string    body    Region ID.
  --basic_config.subnet_id
    required    string    body    Subnet network ID.
  --basic_config.vpc_id
    required    string    body    VPC ID.
  --flavor_ref
    required    string    body    Spec code, format rds.supabase.{...}.
  --mode
    required    string    body    Deployment mode. Only Single is supported currently.
  --name
    required    string    body    Supabase application name, 4-64 characters.
  --password
    required    string    body    Password of the default user supabase.
  --storage_component.enabled
    required    boolean    body    Whether to enable the Storage component. When enabled=false, bucket_name/ak/sk must all be empty; when enabled=true, all are required.
  --version
    required    string    body    Supabase version number, format x.y.z.
  --basic_config.time_zone
    optional    string    body    UTC time zone (optional).
  --data_vip
    optional    string    body    Specified instance internal IP (optional). IPv4 format.
  --existing_instance.database_name
    optional    string    body    Integrated database username.
  --existing_instance.database_pwd
    optional    string    body    Database password for the connection.
  --existing_instance.instance_id
    optional    string    body    Database instance ID (must be a PostgreSQL instance).
  --manage_type
    optional    string    body    Instance management mode. Default newly_instance.
  --managed_instance.availability_zone
    optional    string    body    Availability zone, Single mode uses one, must match top-level master AZ.
  --managed_instance.charge_info.charge_mode
    optional    string    body    Billing mode
     
     Value range:
     
     - **prePaid**: indicates the yearly/monthly billing mode.
     - **postPaid**: indicates the pay-per-use billing mode.
  --managed_instance.charge_info.is_auto_pay
    optional    boolean    body    Whether the order will be automatically paid when yearly/monthly instances are created. This parameter does not affect the payment mode of automatic renewal.
     
     - **true**: indicates the order will be automatically paid.
     - **false**: indicates the order will be manually paid. The default value is **false**.
  --managed_instance.charge_info.is_auto_renew
    optional    boolean    body    Whether automatic renewal is enabled for yearly/monthly instances. The renewal period is the same as the original period and the order will be automatically paid.
     
     - **true**: indicates that automatic renewal is enabled.
     - **false**: indicates that automatic renewal is disabled. The default value is **false**.
  --managed_instance.charge_info.period_num
    optional    integer    body    Subscription period. This parameter is valid and mandatory if **charge_mode** is set to **prePaid**.
     
     Value range:
     
     When **period_type** is set to **month**, the parameter value ranges from **1** to **9**.
     When **period_type** is set to **year**, the parameter value ranges from **1** to **3**.
  --managed_instance.charge_info.period_type
    optional    string    body    Subscription type
     
     Value range:
     
     - **month**: indicates that the service is subscribed by month.
     - **year**: indicates that the service is subscribed by year.
  --managed_instance.configuration_id
    optional    string    body    Parameter template ID (optional).
  --managed_instance.data_vip
    optional    string    body    Internal IP (optional).
  --managed_instance.datastore.type
    optional    string    body    Database engine.
  --managed_instance.datastore.version
    optional    string    body    Database version.
  --managed_instance.enterprise_project_id
    optional    string    body    Enterprise project ID.
  --managed_instance.flavor_ref
    optional    string    body    PG instance spec code.
  --managed_instance.password
    optional    string    body    Database password.
  --managed_instance.port
    optional    integer    body    Database port, 2100-9500, default 5432.
  --managed_instance.security_group_id
    optional    string    body    Security group ID.
  --managed_instance.tags.[N].key
    optional    string    body    Tag key. Each tag key contains 1 to 128 Unicode characters.
    It can contain letters, digits, spaces, and special characters _.:=+-@, but cannot start or end with a space or start with **sys**.
  --managed_instance.tags.[N].value
    optional    string    body    Tag value. Each tag value contains a maximum of 255 Unicode characters.
    It can be an empty string. It can contain letters, digits, spaces, and special characters _.:=+-@.
  --managed_instance.volume.size
    optional    integer    body    Disk size (GB).
  --managed_instance.volume.type
    optional    string    body    Disk type.
  --security_group_id
    optional    string    body    Specified instance security group (optional). UUID format.
  --storage_component.ak
    optional    string    body    Access key ID, 1-32 characters. Required when enabled=true.
  --storage_component.bucket_name
    optional    string    body    Bucket name, 3-64 characters. Required when enabled=true.
  --storage_component.sk
    optional    string    body    Secret access key, 1-64 characters. Required when enabled=true.
  --storage_component.type
    optional    string    body    Object storage type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS CreateSupabaseApplication --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS CreateSupabaseApplication --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "availability_zone": "value",
    "basic_config": {
      "region": "value",
      "subnet_id": "value",
      "time_zone": "value",
      "vpc_id": "value"
    },
    "data_vip": "value",
    "existing_instance": {
      "database_name": "value",
      "database_pwd": "value",
      "instance_id": "value"
    },
    "flavor_ref": "value",
    "manage_type": "value",
    "managed_instance": {
      "availability_zone": "value",
      "charge_info": {
        "charge_mode": "value",
        "is_auto_pay": true,
        "is_auto_renew": true,
        "period_num": 1,
        "period_type": "value"
      },
      "configuration_id": "value",
      "data_vip": "value",
      "datastore": {
        "type": "value",
        "version": "value"
      },
      "enterprise_project_id": "value",
      "flavor_ref": "value",
      "password": "value",
      "port": 1,
      "security_group_id": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "volume": {
        "size": 1,
        "type": "value"
      }
    },
    "mode": "value",
    "name": "value",
    "password": "value",
    "security_group_id": "value",
    "storage_component": {
      "ak": "value",
      "bucket_name": "value",
      "enabled": true,
      "sk": "value",
      "type": "value"
    },
    "version": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS CreateSupabaseApplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 202)

```json
{
  "application_id": "3a1f7fc8-3307-42a7-aa6f-42c8b9b8f8c5",
  "instance_id": "490a4a08-ef4b-44c5-94be-3051ef9e4fce",
  "instance_job_id": "0e2eda62-1d42-4d64-a9d1-4e9aa9cd994f",
  "job_id": "dff1d289-4d03-4942-8b9f-463ea07c000d",
  "order_id": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
