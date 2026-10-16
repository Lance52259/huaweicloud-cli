# RegisterDmsKafkaInstance

This API is used to register a DMS Kafka instance.

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/lts/dms/kafka-instance`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    body    kafka ID
  --kafka_name
    required    string    body    Kafka Name
  --connect_info.pwd
    optional    string    body    password
  --connect_info.user_name
    optional    string    body    account
```

## Examples

1. Run `hcloud LTS RegisterDmsKafkaInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS RegisterDmsKafkaInstance --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "connect_info": {
      "pwd": "value",
      "user_name": "value"
    },
    "instance_id": "value",
    "kafka_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud LTS RegisterDmsKafkaInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_id": "3f4a92ff-7f65-489f-a36a-fadbaaxxxxx6"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LTS.1719",
  "error_msg": "kafka user or password wrong"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.0010",
  "error_msg": "The system encountered an internal error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
