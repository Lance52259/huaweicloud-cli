# ListConnections

This API is used to querying the instance connection list.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/list-connections`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --condition
    optional    string    query    Keywords such as the DB instance address, instance name, and remarks
  --connection_type
    optional    string    query    Connection type. NORMAL indicates that a connection is created, and SHARE indicates that a connection is shared by others.
  --datastore_type
    optional    string    query    DB engine
  --instance_id
    optional    string    query    Instance ID
  --limit
    optional    integer    query    Number of records to be queried. The default value is 10. The value cannot be a negative number. The minimum value is 1 and the maximum value is 200.
  --network_type
    optional    string    query    Database source
  --offset
    optional    integer    query    Query offset. If offset is set to N, the resource query starts from the N+1 data entry. The default value is 0, indicating that the query starts from the first data entry. The value must be a number but cannot be a negative number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListConnections --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListConnections --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "condition": "value",
    "connection_type": "value",
    "datastore_type": "value",
    "instance_id": "value",
    "limit": 1,
    "network_type": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListConnections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_record
    integer    Total records
  das_conn_info_list.[N].connection_id
    string    Connection ID
  das_conn_info_list.[N].instance_id
    string    Instance ID
  das_conn_info_list.[N].instance_name
    string    Instance name
  das_conn_info_list.[N].network_type
    string    Database source
  das_conn_info_list.[N].engine_type
    string    DB engine
  das_conn_info_list.[N].datastore_version
    string    Data storage version
  das_conn_info_list.[N].user_name
    string    Username
  das_conn_info_list.[N].database_name
    string    Database name
  das_conn_info_list.[N].is_save_password
    boolean    Whether to store a password
  das_conn_info_list.[N].ip_address
    string    IP address
  das_conn_info_list.[N].port
    integer    Port number
  das_conn_info_list.[N].remarks
    string    Remarks
  das_conn_info_list.[N].create_at
    integer    Time when a connection was created
  das_conn_info_list.[N].status
    string    Status. NORMAL - normal, INSTANCE_DELETE - An instance is deleted.
  das_conn_info_list.[N].conn_share_type
    string    Connection type. NORMAL - normal connection, SHARE - shared connection.
  das_conn_info_list.[N].shared_user_name
    string    Sharer name
  das_conn_info_list.[N].shared_user_id
    string    Sharer ID
  das_conn_info_list.[N].expired_time
    integer    Time when a shared connection expires
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "das_conn_info_list": [
    {
      "conn_share_type": "NORMAL",
      "connection_id": "bcca4e8e-f0d8-4f96-b359-393a66d29c09",
      "create_at": 1738745756479,
      "datastore_version": "mysql 5.7.44",
      "engine_type": "mysql",
      "instance_id": "364a5d0498974d459782975e8b65bc13in01",
      "instance_name": "rds-mysql-2502",
      "ip_address": "192.168.0.204",
      "is_save_password": true,
      "network_type": "rds",
      "port": 3306,
      "status": "NORMAL",
      "user_name": "root"
    }
  ],
  "total_record": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
