# ListConnections

This API is used to query the connection list by connection type.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/connections`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --connection_id
    optional    string    query    Connection ID.
  --create_time
    optional    string    query    Use commas (,) to separate time ranges. Example: 2024-05-17T07:46:00.414Z,2024-05-20T07:46:00.999Z
  --db_type
    optional    string    query    Connection type.
    - mysql
    - oracle
    - postgresql
    - mongodb
  --description
    optional    string    query    Connection description.
  --enterprise_project_id
    optional    string    query    The enterprise project ID.
  --fetch_all
    optional    boolean    query    If the value is **true**, the **offset** and **limit** parameters become invalid and all records are returned.
  --inst_id
    optional    string    query    DB instance ID.
  --ip
    optional    string    query    Connection IP address.
  --limit
    optional    integer    query    Maximum number of records that can be returned. The default value is 10.
  --name
    optional    string    query    Connection name, which is case insensitive.
  --offset
    optional    integer    query    Offset. The default value is 0, indicating that the records after this offset will be queried.
  --sort_dir
    optional    string    query    Result sorting order. The value can be **desc** (descending order) or **asc** (ascending order). The default value is **desc**.
  --sort_key
    optional    string    query    Keyword by which the returned results are sorted. The default value is **created_at**.
    Values: **name**, **db_type**, **inst_id**, **ip**, **created_at**, **description**, and **tag_value**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ListConnections/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ListConnections/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "connection_id": "value",
    "create_time": "value",
    "db_type": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "fetch_all": true,
    "inst_id": "value",
    "ip": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ListConnections/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  connections.[N].connection_id
    string    Connection ID.
  connections.[N].name
    string    Name of a connection.
  connections.[N].create_time
    integer    Time when a connection is created, in timestamp format
  connections.[N].db_type
    string    Connection type.
    Values: **mysql**, **postgresql**, **mongodb**, and **oracle**
  connections.[N].config.driver_name
    string    Driver name.
  connections.[N].endpoint.id
    string    Database information ID.
  connections.[N].endpoint.endpoint_name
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
  connections.[N].endpoint.ip
    string    Database IP address.Constraints:- If the database is a self-managed MongoDB database, use colons (:) to separate the database IP address and port number, and use commas (,) to separate multiple values. A maximum of three IP addresses or domain names are supported.- If the database is a DDS DB instance, use colons (:) to separate a database IP address and port number, and use commas (,) to separate multiple values.- If the database is a cluster Redis database, enter the IP addresses and port numbers of all shards in the source cluster Redis database. Use colons (:) to separate a database IP address and port number, and use commas (,) to separate multiple values. You are advised to enter the IP address of the slave node of a cluster shard. A maximum of 32 IP addresses or domain names can be entered. Separate multiple values with commas (,).Example:- MySQL: ip- MongoDB: ip:port,ip:port,ip:port- DDS: ip:port,ip:port- Cluster Redis: ip:port,ip:port
  connections.[N].endpoint.db_port
    string    Database port.
    
    The value is an integer ranging from 1 to 65535.
  connections.[N].endpoint.db_user
    string    Database username.
  connections.[N].endpoint.db_password
    string    Database password.
  connections.[N].endpoint.instance_id
    string    ID of a Huawei Cloud DB instance.
  connections.[N].endpoint.instance_name
    string    Name of a Huawei Cloud DB instance.
  connections.[N].endpoint.db_name
    string    Database name. Example:
    - oracle: serviceName.orcl.
  connections.[N].vpc.vpc_id
    string    ID of the VPC of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to the VPC console and view the VPC ID on the VPC details page.
    Method 2: Query the VPC ID through the VPC API. For details, see "Querying VPCs."
  connections.[N].vpc.subnet_id
    string    ID of the subnet of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to VPC console and click the target subnet on the **Subnets** page. You can view the network ID on the displayed page.
    Method 2: Query the subnet ID through the VPC API. For details, see "Querying Subnets."
  connections.[N].vpc.security_group_id
    string    ID of the security group of the DB instance. To obtain the ID, perform the following steps:
    Method 1: Log in to the VPC console and view the security group ID on the security group details page.
    Method 2: Query the security group ID through the VPC API. For details, see "Querying Security Groups."
  connections.[N].ssl.ssl_link
    boolean    Whether SSL is enabled. If SSL is enabled, the value of this parameter is **true**.
  connections.[N].ssl.ssl_cert_name
    string    SSL certificate name.
  connections.[N].ssl.ssl_cert_key
    string    SSL certificate content, which is encrypted using Base64.
  connections.[N].ssl.ssl_cert_check_sum
    string    The checksum value of the SSL certificate, which is used for backend verification. This parameter is mandatory for secure connection to the source database.
  connections.[N].ssl.ssl_cert_password
    string    SSL certificate password. This parameter is mandatory if the certificate file name extension is .p12.
  connections.[N].enterprise_project_id
    string    Enterprise project ID.
  connections.[N].description
    string    Description.
  count
    integer    Total number of items in the list, which is irrelevant to pagination.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connections": [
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
  ],
  "count": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
