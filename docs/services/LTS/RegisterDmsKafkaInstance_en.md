# RegisterDmsKafkaInstance

This API is used to register a DMS Kafka instance.

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/lts/dms/kafka-instance`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS RegisterDmsKafkaInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS RegisterDmsKafkaInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "connect_info": {
      "pwd": "2222",
      "user_name": "111"
    },
    "instance_id": "3f4a92ff-7f65-489f-a36a-fadbaa332d06",
    "kafka_name": "kafka-wjyTest"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS RegisterDmsKafkaInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
