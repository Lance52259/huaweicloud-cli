# ListInstances

This API is used to query DB instances.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET 01 /v3/{{project_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --datastore_type
    optional    string    query    Database type. Its value can be any of the following and is case-sensitive:
     - **MySQL**
     - **PostgreSQL**
     - **SQLServer**
     - **MariaDB**
  --eps_id
    optional    string    query    Enterprise project id.
  --group_type
    optional    string    query    the parameter set flexus when query flexusrds, other scenarios left empty
  --id
    optional    string    query    Instance ID
     
     The asterisk (\*) is reserved for the system. If the instance ID starts with \*, it indicates that a fuzzy match is performed based on the value following \*. Otherwise, an exact match is performed based on the instance ID. The value cannot contain only asterisks (\*).
  --limit
    optional    integer    query    Number of records to be queried. The default value is **100**. The value cannot be a negative number. The minimum value is **1** and the maximum value is **100**.
  --name
    optional    string    query    DB instance name
     
     The asterisk (\*) is reserved for the system. If the instance name starts with \*, it indicates that a fuzzy match is performed based on the value following \*. Otherwise, an exact match is performed based on the instance name. The value cannot contain only asterisks (\*).
  --offset
    optional    integer    query    Index offset. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. The value is **0** by default, indicating that the query starts from the first piece of data. The value cannot be a negative number.
  --subnet_id
    optional    string    query    Subnet ID
  --tags
    optional    string    query    Queries based on the instance tag keys and values.            {key} indicates the tag key. It must be unique and cannot be empty. Tag key, which contains a maximum of 127 Unicode characters. **key** cannot be an empty string, a space, or left blank. Before using **key**, delete single-byte character (SBC) spaces before and after the value. The value cannot contain the following special characters: +/?#&=,%
     {value} indicates the tag value, which can be empty. Tag value, which contains a maximum of 255 Unicode characters. Before using this parameter, delete SBC spaces before and after the value. The value cannot contain the following special characters: +/?#&=,% If the value is empty, it indicates **any_value** (querying any value).
     To query instances with multiple tag keys and values, separate key-value pairs with commas (,). A maximum of 10 key-value pairs are supported.
  --type
    optional    string    query    Query by instance type. The value can be **Single**, **Ha**, or **Replica**, which corresponds to single DB instances, primary/standby DB instances, and read replicas, respectively.
  --vpc_id
    optional    string    query    VPC ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "datastore_type": "value",
    "eps_id": "value",
    "group_type": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "subnet_id": "value",
    "tags": "value",
    "type": "value",
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "backup_strategy": {
        "keep_days": 7,
        "start_time": "19:00-20:00"
      },
      "charge_info": {
        "charge_mode": "postPaid"
      },
      "created": "2018-08-20T02:33:49+0800",
      "datastore": {
        "type": "MySQL",
        "version": "5.7"
      },
      "db_user_name": "root",
      "disk_encryption_id": "",
      "enable_ssl": true,
      "enterprise_project_id": "0",
      "flavor_ref": "rds.mysql.s1.large",
      "id": "ed7cc6166ec24360a5ed5c5c9c2ed726in01",
      "maintenance_window": "02:00-06:00",
      "name": "mysql-0820-022709-01",
      "nodes": [
        {
          "availability_zone": "bbb",
          "id": "06f1c2ad57604ae89e153e4d27f4e4b8no01",
          "name": "mysql-0820-022709-01_node0",
          "role": "master",
          "status": "ACTIVE"
        }
      ],
      "port": 3306,
      "private_ips": [
        "192.168.0.142"
      ],
      "public_dns_names": [
        "example3.com.",
        "example4.com."
      ],
      "public_ips": [
        "10.154.219.187",
        "10.154.219.186"
      ],
      "read_only_by_user": false,
      "region": "aaa",
      "related_instance": [],
      "security_group_id": "38815c5c-482b-450a-80b6-0a301f2afd97",
      "status": "ACTIVE",
      "subnet_id": "45557a98-9e17-4600-8aec-999150bc4eef",
      "switch_strategy": "reliability",
      "tags": [
        {
          "key": "rds001",
          "value": "rds001"
        }
      ],
      "time_zone": "UTC",
      "type": "Single",
      "updated": "2018-08-20T02:33:50+0800",
      "volume": {
        "size": 100,
        "type": "ULTRAHIGH"
      },
      "vpc_id": "b21630c1-e7d3-450d-907d-39ef5f445ae7"
    }
  ],
  "total_count": 1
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
