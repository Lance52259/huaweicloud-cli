# ListSessions

This API is used to query sessions of instance nodes.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/nodes/{{node_id}}/sessions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --node_id
    required    string    path    Specifies the node ID. The following nodes can be queried: mongos nodes in the cluster, and all nodes in the replica set and single node instances.
  --cost_time
    optional    integer    query    Specifies the duration. The unit is us. If this parameter is left empty, the sessions in which cost_time is empty are queried. You can also set this parameter based on the service requirements, indicating that the sessions in which the value of cost_time exceeds the specified value are queried.
  --limit
    optional    integer    query    Specifies the number of records to be queried. The value range is [1, 20]. The default value is 10, indicating that 10 records are returned.
  --namespace
    optional    string    query    Specifies the namespace. If this parameter is left blank, the sessions in which namespace is empty are queried. You can also specify the value based on the service requirements.
  --offset
    optional    integer    query    Specifies the index position.
    If offset is set to N, the resource query starts from the N+1 piece of data. The value is 0 by default, indicating that the query starts from the first piece of data. The value cannot be a negative number.
  --plan_summary
    optional    string    query    Specifies the execution plan description. If this parameter is left empty, sessions in which plan_summary is empty are queried. You can also specify an execution plan, for example:
    COLLSCAN
    IXSCAN
    FETCH
    SORT
    LIMIT
    SKIP
    COUNT
    COUNT_SCAN
    TEXT
    PROJECTION
  --type
    optional    string    query    Specifies the operation type. If this parameter is left empty, sessions in which type is empty are queried. You can also specify an operation type, for example:
    none
    update
    insert
    query
    command
    getmore
    remove
    killcursors
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS ListSessions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS ListSessions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "node_id": "value",
    "project_id": "value"
  },
  "query": {
    "cost_time": 1,
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "plan_summary": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDS ListSessions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Indicates the total number of records.
  sessions.[N].id
    string    Indicates the session ID.
  sessions.[N].active
    boolean    Indicates that whether the current session is active.
    If the value is "true", the session is active.
    If the value is "false", the session is inactive.
  sessions.[N].operation
    string    Indicates the operation.
  sessions.[N].type
    string    Indicates the operation type.
  sessions.[N].cost_time
    string    Indicates the duration. The unit is us.
  sessions.[N].plan_summary
    string    Indicates the execution plan description.
  sessions.[N].host
    string    Indicates the host.
  sessions.[N].client
    string    Indicates the client address.
  sessions.[N].description
    string    Indicates the connection description.
  sessions.[N].namespace
    string    Indicates the namespace.
  sessions.[N].db
    string    Name of the database being operated.
  sessions.[N].user
    string    User name. Only supported in version 4.2 and above. If this field cannot be displayed, please upgrade the kernel version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sessions": [
    {
      "active": true,
      "client": "172.16.41.233:50700",
      "cost_time": "25",
      "db": "test",
      "description": "conn20",
      "host": "host-172-16-27-182:8635",
      "id": "shard_1:7201646",
      "namespace": "admin.$cmd.aggregate",
      "operation": "{\"getMore\":4.9473050217983027E18,\"collection\":\"$cmd.aggregate\",\"batchSize\":101.0,\"lsid\":{\"id\":{\"$binary\":{\"base64\":\"9FhcBFVeTzafCH8BUZrLjQ\\=\\=\",\"subType\":\"03\"}},\"uid\":{\"$binary\":{\"base64\":\"O0CMtIVItQN4IsEOsJdrPL8s7jv5xwh5a/A5Qfvs2A8\\=\",\"subType\":\"00\"}}},\"$clusterTime\":{\"clusterTime\":{\"$timestamp\":{\"t\":1.614047961E9,\"i\":1.0}},\"signature\":{\"hash\":{\"$binary\":{\"base64\":\"HxUWu68VyfvQFivWjHQDdJj/3YQ\\=\",\"subType\":\"00\"}},\"keyId\":6.9312672235666801E18}},\"$client\":{\"driver\":{\"name\":\"PyMongo\",\"version\":\"3.6.1\"},\"os\":{\"type\":\"Linux\",\"name\":\"Linux\",\"architecture\":\"x86_64\",\"version\":\"4.18.0-147.5.1.0.h269.eulerosv2r9.x86_64\"},\"platform\":\"CPython 3.7.4.final.0\",\"mongos\":{\"host\":\"host-172-16-61-110:8635\",\"client\":\"127.0.0.1:33420\",\"version\":\"4.0.3\"}},\"$configServerState\":{\"opTime\":{\"ts\":{\"$timestamp\":{\"t\":1.614047961E9,\"i\":1.0}},\"t\":2.0}},\"$db\":\"admin\"}",
      "plan_summary": "COLLSCAN",
      "type": "getmore",
      "user": "admin"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
