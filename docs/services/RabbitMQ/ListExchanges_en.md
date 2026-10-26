# ListExchanges

This API is used to query exchanges.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `GET /v2/rabbitmq/{{project_id}}/instances/{{instance_id}}/vhosts/{{vhost}}/exchanges`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --vhost
    required    string    path    Virtual host name. If the name contains a slash (/), replace it with \_\_F_SLASH__. Otherwise, the calling fails. For example, if the virtual host name is **/test**, the input parameter is **__F_SLASH__test**.
  --limit
    optional    integer    query    Number of records on each page. Range: 0–50. The default value is 10.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RabbitMQ ListExchanges --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RabbitMQ ListExchanges --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "vhost": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RabbitMQ ListExchanges --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Number of displayed records.
  total
    integer    Total number of results in a query.
  items.[N].durable
    boolean    Indicates whether data persistence is enabled.
  items.[N].default
    boolean    Indicates whether the exchange is default.
  items.[N].internal
    boolean    Indicates whether the exchange is internal.
  items.[N].arguments
    object    Parameter list.
  items.[N].name
    string    Exchange name.
  items.[N].auto_delete
    boolean    Indicates whether automatic deletion is enabled.
  items.[N].type
    string    **Definition**
    x-delayed-type
    **Range**
    - **direct**: Exchanges route messages to matching queues based on the routing keys.
    - **fanout**: Exchanges route messages to all bound queues.
    - **topic**: Exchanges route messages to queues based on routing key wildcard matching.
    - **headers**: Exchanges are related to the message headers. Routing keys are not used. Exchanges route messages based on matching between key-value pairs in the message headers and the binding (a key-value pair).
  items.[N].vhost
    string    Virtual host.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "arguments": {
        "x-delayed-type": "header"
      },
      "auto_delete": false,
      "default": false,
      "durable": true,
      "internal": false,
      "name": "Exchange-name",
      "type": "direct",
      "vhost": "default"
    }
  ],
  "size": 1,
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
