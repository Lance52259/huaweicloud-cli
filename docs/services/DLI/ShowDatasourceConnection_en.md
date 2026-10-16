# ShowDatasourceConnection

This API is used to query a created basic datasource connection.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v2.0/{{project_id}}/datasource-connection/{{connection_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID, which is the UUID of a datasource connection.
```

## Examples

```bash
hcloud DLI ShowDatasourceConnection --cli-profile=profileName --project_id=value --connection_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  available_queue_info
    array    Information about the queue bound to the current datasource connection.
  available_queue_info.err_msg
    string    Detailed error message when the status is FAILED.
  available_queue_info.name
    string    Queue name.
  available_queue_info.status
    string    Whether the request is executed. Value true indicates that the request is executed.
  available_queue_info.update_time
    integer    Job update time, in milliseconds.
  available_queue_info.uuid
    string    UUID.
  cluster_name
    string    Name of the Serverless Spark queue. For the datasource connection established in SQL queue mode, this field is left blank.
  connection_id
    string    Connection ID, which is the UUID of a datasource connection.
  connection_url
    string    Connection URL used to create a datasource association table.
  create_time
    integer    Time when a connection is created. The time is converted to a UTC timestamp.
  destination
    string    Queue access address entered by the user during connection creation.
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is executed.
  message
    string    System prompt. If execution succeeds, the message is left blank.
  name
    string    User-defined connection name.
  process
    number    Progress of the datasource connection that is being created. The value ranges from 0.0 to 1.0, indicating 0% to 100%.
  service
    string    The peer service (CloudTable/CloudTable.OpenTSDB/MRS.OpenTSDB/DWS/RDS/CSS) specified by the user during connection creation.
  state
    string    Connection status. CREATING: The datasource connection is being created. ACTIVE: The datasource connection is successfully created and properly connected to the destination address. FAILED: The datasource connection fails to be created. DELETED: The datasource connection has been deleted.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "available_queue_info": [
    {
      "err_msg": "msg",
      "name": "queue1",
      "status": "FAILED",
      "update_time": 1516952770835,
      "uuid": "4a042bd8-435b-44f3-8efa-72c3fcfcc8cd"
    }
  ],
  "cluster_name": "string",
  "connection_id": "378eb1e6-521d-41a4-a41c-bbb58f34a6d6",
  "connection_url": "cloudtable-cf82-zk3-pa6HnHpf.cloudtable.com:2181,cloudtable-cf82-zk2-weBkIrjI.cloudtable.com:2181,cloudtable-cf82-zk1-WY09px9l.cloudtable.com:2181",
  "create_time": 1566180327674,
  "destination": "cloudtable-cf82-zk3-pa6HnHpf.cloudtable.com:2181,cloudtable-cf82-zk2-weBkIrjI.cloudtable.com:2181,cloudtable-cf82-zk1-WY09px9l.cloudtable.com:2181",
  "is_success": true,
  "message": "\"\"",
  "name": "op",
  "process": 0,
  "service": "CloudTable.OPENTSDB",
  "state": "CREATING"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
