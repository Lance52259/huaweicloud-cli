# ShowInstanceNodes

This APi is used to query instance broker information.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/{{engine}}/instances/{{instance_id}}/nodes`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine
    required    string    path    **Definition**
    Message engine type.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records to query.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    0
```

## Examples

1. Run `hcloud RocketMQ ShowInstanceNodes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ ShowInstanceNodes --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "engine": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud RocketMQ ShowInstanceNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  nodes.[N].id
    string    **Definition**
    ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  nodes.[N].broker_name
    string    **Definition**
    Broker name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  nodes.[N].broker_id
    integer    **Definition**
    Broker ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  nodes.[N].address
    string    **Definition**
    Address.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  nodes.[N].public_address
    string    **Definition**
    Public IP address.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  total
    integer    **Definition**
    Total number.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "nodes": [
    {
      "address": "0.0.0.2",
      "broker_id": "broker-1",
      "broker_name": "broker-name-1",
      "id": "node-1",
      "public_address": "1.0.0.2"
    },
    {
      "address": "0.0.0.1",
      "broker_id": "broker-2",
      "broker_name": "broker-name-2",
      "id": "node-2",
      "public_address": "1.0.0.1"
    }
  ],
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
