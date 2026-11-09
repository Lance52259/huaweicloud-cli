# CreateConnection

This API is used to create a single connection. The connection database can be an on-premises database or an RDS DB instance. Currently, the supported DB engines include MySQL, PostgreSQL, Oracle, and MongoDB.

- Service: DRS (DRS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/connections`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --db_type
    required    string    body    Connection type. The value can be one of the following:
    - mysql
    - postgresql
    - mongodb
    - oracle
  --endpoint.db_password
    required    string    body    Database password.
  --endpoint.db_user
    required    string    body    Database username.
  --endpoint.endpoint_name
    required    string    body    Database scenario type. The value can be one of the following:
    - oracle: On-premises Oracle database.
    - ecs_oracle: Oracle database built on Huawei Cloud ECS.
    - cloud_gaussdbv5: Huawei Cloud distributed GaussDB database.
    - mysql: MySQL database on other clouds or on-premises.
    - ecs_mysql: MySQL database built on Huawei Cloud ECS.
    - cloud_mysql: Huawei Cloud RDS for MySQL database.
    - redis: On-premises Redis database.
    - ecs_redis: Redis database built on Huawei Cloud ECS.
    - rediscluster: On-premises cluster Redis database.
    - ecs_rediscluster: Cluster Redis database built on Huawei Cloud ECS.
    - cloud_gaussdb_redis: Huawei Cloud GeminiDB Redis.
    - postgresql: On-premises PostgreSQL database.
    - ecs_postgresql: PostgreSQL database built on Huawei Cloud ECS.
    - cloud_postgresql: Huawei Cloud RDS for PostgreSQL database.
    - mongodb: On-premises MongoDB database.
    - ecs_mongodb: MongoDB database built on Huawei Cloud ECS.
    - cloud_mongodb: Huawei Cloud DDS database.
  --name
    required    string    body    Name of a connection. Notes: The connection name can be 4 to 50 characters in length. It is case-insensitive and can contain only letters, digits, hyphens (-), and underscores (_).
  --cloud.az_code
    optional    string    body    Name of the AZ where the database is located.
  --cloud.project_id
    optional    string    body    Project ID of a tenant in a region. For details about how to obtain the project ID, see "Obtaining a Project ID".
  --cloud.region
    optional    string    body    Specifies the region ID. This parameter is mandatory when the DB instance is a database built on Huawei Cloud ECS or Huawei Cloud database. For details, see "Regions and Endpoints."
    Note: If the region has subprojects, the region ID is a combination of regional project ID and subproject ID, which are combined by an underscore (_), for example, cn-north-4_abc.
  --config.driver_name
    optional    string    body    Driver name.
  --description
    optional    string    body    The description contains a maximum of 255 characters.
  --endpoint.db_name
    optional    string    body    Database name. Example:
    - oracle: serviceName.orcl.
  --endpoint.db_port
    optional    string    body    Database port.
    
    The value is an integer ranging from 1 to 65535.
  --endpoint.id
    optional    string    body    Database information ID.
  --endpoint.instance_id
    optional    string    body    ID of a Huawei Cloud DB instance.
  --endpoint.instance_name
    optional    string    body    Name of a Huawei Cloud DB instance.
  --endpoint.ip
    optional    string    body    Database IP address.Constraints:- If the database is a self-managed MongoDB database, use colons (:) to separate the database IP address and port number, and use commas (,) to separate multiple values. A maximum of three IP addresses or domain names are supported.- If the database is a DDS DB instance, use colons (:) to separate a database IP address and port number, and use commas (,) to separate multiple values.- If the database is a cluster Redis database, enter the IP addresses and port numbers of all shards in the source cluster Redis database. Use colons (:) to separate a database IP address and port number, and use commas (,) to separate multiple values. You are advised to enter the IP address of the slave node of a cluster shard. A maximum of 32 IP addresses or domain names can be entered. Separate multiple values with commas (,).Example:- MySQL: ip- MongoDB: ip:port,ip:port,ip:port- DDS: ip:port,ip:port- Cluster Redis: ip:port,ip:port
  --enterprise_project_id
    optional    string    body    The enterprise project ID.
  --ssl.ssl_cert_check_sum
    optional    string    body    The checksum value of the SSL certificate, which is used for backend verification. This parameter is mandatory for secure connection to the source database.
  --ssl.ssl_cert_key
    optional    string    body    SSL certificate content, which is encrypted using Base64.
  --ssl.ssl_cert_name
    optional    string    body    SSL certificate name.
  --ssl.ssl_cert_password
    optional    string    body    SSL certificate password. This parameter is mandatory if the certificate file name extension is .p12.
  --ssl.ssl_link
    optional    boolean    body    Whether SSL is enabled. If SSL is enabled, the value of this parameter is **true**.
  --vpc.security_group_id
    optional    string    body    ID of the security group of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to the VPC console and view the security group ID on the security group details page.
    Method 2: Query the security group ID through the VPC API. For details, see "Querying Security Groups."
  --vpc.subnet_id
    optional    string    body    ID of the subnet of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to VPC console and click the target subnet on the **Subnets** page. You can view the network ID on the displayed page.
    Method 2: Query the subnet ID through the VPC API. For details, see "Querying Subnets."
  --vpc.vpc_id
    optional    string    body    ID of the VPC of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to the VPC console and view the VPC ID on the VPC details page.
    Method 2: Query the VPC ID through the VPC API. For details, see "Querying VPCs."
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS CreateConnection/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS CreateConnection/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cloud": {
      "az_code": "cn-north-4a: CN North-Beijing4, AZ1",
      "project_id": "054ba152d480d55b2f5dc0069e7ddef0",
      "region": "cn-north-4: CN North-Beijing4, cn-east-3: CN East-Shanghai1, cn-south-1: CN South-Guangzhou"
    },
    "config": {
      "driver_name": "string"
    },
    "db_type": "mysql",
    "description": "string",
    "endpoint": {
      "db_name": "string",
      "db_password": "******",
      "db_port": "3306",
      "db_user": "root",
      "endpoint_name": "oracle",
      "id": "string",
      "instance_id": "string",
      "instance_name": "string",
      "ip": "MySQL: ip; MongoDB: ip:port,ip:port,ip:port; DDS: ip:port,ip:port; Cluster Redis: ip:port,ip:port"
    },
    "enterprise_project_id": "string",
    "name": "string",
    "ssl": {
      "ssl_cert_check_sum": "string",
      "ssl_cert_key": "string",
      "ssl_cert_name": "string",
      "ssl_cert_password": "string",
      "ssl_link": true
    },
    "vpc": {
      "security_group_id": "2a1f7fc8-3307-42a7-aa6f-42c8b9b8f8c5",
      "subnet_id": "54886391-4bf0-443a-8145-e2bfacfdf5ca",
      "vpc_id": "ab155e40-35f2-4463-b22b-c67a56e2fbb9"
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
hcloud DRS CreateConnection/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  connection_id
    string    Connection ID.
  name
    string    Name of a connection.
  create_time
    integer    Time when a connection is created, in timestamp format
  db_type
    string    Connection type.
    Values: **mysql**, **postgresql**, **mongodb**, and **oracle**
  config.driver_name
    string    Driver name.
  endpoint.id
    string    Database information ID.
  endpoint.endpoint_name
    string    Database scenario type. The value can be one of the following:
    - oracle: On-premises Oracle database.
    - ecs_oracle: Oracle database built on Huawei Cloud ECS.
    - cloud_gaussdbv5: Huawei Cloud distributed GaussDB database.
    - mysql: MySQL database on other clouds or on-premises.
    - ecs_mysql: MySQL database built on Huawei Cloud ECS.
    - cloud_mysql: Huawei Cloud RDS for MySQL database.
    - redis: On-premises Redis database.
    - ecs_redis: Redis database built on Huawei Cloud ECS.
    - rediscluster: On-premises cluster Redis database.
    - ecs_rediscluster: Cluster Redis database built on Huawei Cloud ECS.
    - cloud_gaussdb_redis: Huawei Cloud GeminiDB Redis.
    - postgresql: On-premises PostgreSQL database.
    - ecs_postgresql: PostgreSQL database built on Huawei Cloud ECS.
    - cloud_postgresql: Huawei Cloud RDS for PostgreSQL database.
    - mongodb: On-premises MongoDB database.
    - ecs_mongodb: MongoDB database built on Huawei Cloud ECS.
    - cloud_mongodb: Huawei Cloud DDS database.
  endpoint.ip
    string    Database IP address.Constraints:- If the database is a self-managed MongoDB database, use colons (:) to separate the database IP address and port number, and use commas (,) to separate multiple values. A maximum of three IP addresses or domain names are supported.- If the database is a DDS DB instance, use colons (:) to separate a database IP address and port number, and use commas (,) to separate multiple values.- If the database is a cluster Redis database, enter the IP addresses and port numbers of all shards in the source cluster Redis database. Use colons (:) to separate a database IP address and port number, and use commas (,) to separate multiple values. You are advised to enter the IP address of the slave node of a cluster shard. A maximum of 32 IP addresses or domain names can be entered. Separate multiple values with commas (,).Example:- MySQL: ip- MongoDB: ip:port,ip:port,ip:port- DDS: ip:port,ip:port- Cluster Redis: ip:port,ip:port
  endpoint.db_port
    string    Database port.
    
    The value is an integer ranging from 1 to 65535.
  endpoint.db_user
    string    Database username.
  endpoint.db_password
    string    Database password.
  endpoint.instance_id
    string    ID of a Huawei Cloud DB instance.
  endpoint.instance_name
    string    Name of a Huawei Cloud DB instance.
  endpoint.db_name
    string    Database name. Example:
    - oracle: serviceName.orcl.
  vpc.vpc_id
    string    ID of the VPC of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to the VPC console and view the VPC ID on the VPC details page.
    Method 2: Query the VPC ID through the VPC API. For details, see "Querying VPCs."
  vpc.subnet_id
    string    ID of the subnet of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to VPC console and click the target subnet on the **Subnets** page. You can view the network ID on the displayed page.
    Method 2: Query the subnet ID through the VPC API. For details, see "Querying Subnets."
  vpc.security_group_id
    string    ID of the security group of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to the VPC console and view the security group ID on the security group details page.
    Method 2: Query the security group ID through the VPC API. For details, see "Querying Security Groups."
  ssl.ssl_link
    boolean    Whether SSL is enabled. If SSL is enabled, the value of this parameter is **true**.
  ssl.ssl_cert_name
    string    SSL certificate name.
  ssl.ssl_cert_key
    string    SSL certificate content, which is encrypted using Base64.
  ssl.ssl_cert_check_sum
    string    The checksum value of the SSL certificate, which is used for backend verification. This parameter is mandatory for secure connection to the source database.
  ssl.ssl_cert_password
    string    SSL certificate password. This parameter is mandatory if the certificate file name extension is .p12.
  enterprise_project_id
    string    Enterprise project ID.
  description
    string    Description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connection_id": "835e1d79-24ac-411d-a1c8-22c000280659",
  "create_time": 1716879012121,
  "db_type": "mysql",
  "description": "description",
  "endpoint": {
    "db_port": "3306",
    "db_user": "root",
    "endpoint_name": "mysql",
    "ip": "127.0.0.1"
  },
  "enterprise_project_id": "0",
  "name": "DRS-mysql",
  "ssl": {
    "ssl_link": false
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10010065",
  "error_msg": "Connection manager name is already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
