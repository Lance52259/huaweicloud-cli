# ListVhosts

This API is used to query virtual hosts.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `GET /v2/rabbitmq/{{project_id}}/instances/{{instance_id}}/vhosts`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for [querying all instances](ListInstancesDetails.xml) to obtain it. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records on a page.
    **Constraints**:
    N/A
    **Range**:
    0–50
    **Default Value**:
    10
  --offset
    optional    integer    query    **Definition**:
    Offset from which the query starts.
    **Constraints**:
    N/A
    **Range**:
    ≥ 0
    **Default Value**:
    0
```

## Examples

```bash
hcloud RabbitMQ ListVhosts --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    **Definition**:
    Number of current virtual hosts.
    **Range**:
    N/A
  total
    integer    **Definition**:
    Total number of queried virtual hosts.
    **Range**:
    N/A
  items.[N].name
    string    **Definition**:
    Virtual host name.
    **Range**:
    N/A
  items.[N].tracing
    boolean    **Definition**
    Indicates whether to enable message tracing[ The AMQP version does not have this field](tag:hws,hws_hk,hws_eu,srg).
    **Range**
    - **true**: Yes
    - **false**: No
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "name": "/",
      "tracing": false
    },
    {
      "name": "test-vhost1",
      "tracing": false
    },
    {
      "name": "test-vhost10",
      "tracing": false
    },
    {
      "name": "test-vhost2",
      "tracing": false
    },
    {
      "name": "test-vhost3",
      "tracing": false
    },
    {
      "name": "test-vhost4",
      "tracing": false
    },
    {
      "name": "test-vhost5",
      "tracing": false
    },
    {
      "name": "test-vhost6",
      "tracing": false
    },
    {
      "name": "test-vhost7",
      "tracing": false
    },
    {
      "name": "test-vhost8",
      "tracing": false
    }
  ],
  "size": 10,
  "total": 13
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
