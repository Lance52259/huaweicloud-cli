# ListConnection

query instance connection list

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/connections`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --condition
    optional    string    query    database instance address/instance name/remarks and other keywords
  --connection_type
    optional    string    query    connection type
  --curpage
    optional    string    query    Page number
  --datastore_type
    optional    string    query    database engine type
  --instance_id
    optional    string    query    Instance ID
  --network_type
    optional    string    query    database source type
  --perpage
    optional    string    query    Number of records per page
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListConnection --skeleton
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
    "curpage": "value",
    "datastore_type": "value",
    "instance_id": "value",
    "network_type": "value",
    "perpage": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_record
    integer    total record count
  das_conn_info_list.[N].connection_id
    string    Connection ID
  das_conn_info_list.[N].instance_id
    string    Instance ID
  das_conn_info_list.[N].instance_name
    string    instance name
  das_conn_info_list.[N].network_type
    string    database source type
  das_conn_info_list.[N].engine_type
    string    database engine type
  das_conn_info_list.[N].datastore_version
    string    database version
  das_conn_info_list.[N].user_name
    string    username
  das_conn_info_list.[N].database_name
    string    Database name
  das_conn_info_list.[N].is_save_password
    boolean    whether to save password
  das_conn_info_list.[N].ip_address
    string    IP address
  das_conn_info_list.[N].port
    integer    port number
  das_conn_info_list.[N].remarks
    string    remark
  das_conn_info_list.[N].instance_type
    string    instance type
  das_conn_info_list.[N].create_at
    integer    connection creation time
  das_conn_info_list.[N].status
    string    status
  das_conn_info_list.[N].sql_record_flag
    boolean    SQL record switch
  das_conn_info_list.[N].conn_share_type
    string    connection type
  das_conn_info_list.[N].shared_count
    integer    shared user count
  das_conn_info_list.[N].service_type
    string    service type
  das_conn_info_list.[N].shared_user_name
    string    sharer name
  das_conn_info_list.[N].shared_user_id
    string    sharer ID
  das_conn_info_list.[N].expired_time
    integer    shared expiration time
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
