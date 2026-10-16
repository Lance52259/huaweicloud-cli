# ListDatasourceConnections

This API is used to query the list of created basic datasource connections.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v2.0/{{project_id}}/datasource-connection`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --tags
    optional    string    query    Tags.
```

## Examples

```bash
hcloud DLI ListDatasourceConnections --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  connections
    array    Information about datasource connections.
  connections.cluster_name
    string    Name of the Serverless Spark queue. For the datasource connection established in SQL queue mode, this field is left blank.
  connections.connection_id
    string    Connection ID, which is the UUID of a datasource connection.
  connections.connection_url
    string    Connection URL used to create a datasource association table.
  connections.create_time
    integer    Time when a connection is created. The time is converted to a UTC timestamp.
  connections.destination
    string    Queue access address entered by the user during connection creation.
  connections.is_success
    boolean    Whether the request is executed. Value true indicates that the request is executed.
  connections.message
    string    System prompt. If execution succeeds, the message is left blank.
  connections.name
    string    User-defined connection name.
  connections.process
    number    Progress of the datasource connection that is being created. The value ranges from 0.0 to 1.0, indicating 0% to 100%.
  connections.queue_list
    array    Name of the queue bound to the current datasource connection.
  connections.service
    string    The peer service (CloudTable/CloudTable.OpenTSDB/MRS.OpenTSDB/DWS/RDS/CSS) specified by the user during connection creation.
  connections.state
    string    Connection status. CREATING: The datasource connection is being created. ACTIVE: The datasource connection is successfully created and properly connected to the destination address. FAILED: The datasource connection fails to be created. DELETED: The datasource connection has been deleted.
  count
    integer    Total number.
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connections": [
    {
      "cluster_name": "string",
      "connection_id": "378eb1e6-521d-41a4-a41c-bbb58f34a6d6",
      "connection_url": "cloudtable-cf82-zk3-pa6HnHpf.cloudtable.com:2181,cloudtable-cf82-zk2-weBkIrjI.cloudtable.com:2181,cloudtable-cf82-zk1-WY09px9l.cloudtable.com:2181",
      "create_time": 1566180327674,
      "destination": "cloudtable-cf82-zk3-pa6HnHpf.cloudtable.com:2181,cloudtable-cf82-zk2-weBkIrjI.cloudtable.com:2181,cloudtable-cf82-zk1-WY09px9l.cloudtable.com:2181",
      "is_success": true,
      "message": "\"\"",
      "name": "op",
      "process": 0,
      "queue_list": [
        "string"
      ],
      "service": "CloudTable.OPENTSDB",
      "state": "CREATING"
    }
  ],
  "count": 0,
  "is_success": true,
  "message": "\"\""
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
