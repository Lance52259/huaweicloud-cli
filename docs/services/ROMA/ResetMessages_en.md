# ResetMessages

This API is used to retransmit a message.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/mqs/instances/{{instance_id}}/messages/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --action_id
    required    string    query    Retransmission type. Currently, only **resend** is supported.
  --message_offset
    required    number    body    Message offset.
  --partition
    required    integer    body    Partition.
  --topic
    required    string    body    Topic name.
  --consumer_key
    optional    string    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ResetMessages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ResetMessages --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "consumer_key": "string",
    "message_offset": 0,
    "partition": 0,
    "topic": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "action_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ResetMessages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  consumer_key
    string    -
  message_offset
    integer    Message offset.
  partition
    integer    Partition.
  topic
    string    Topic name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "consumer_key": "keyA",
  "message_offset": 4,
  "partition": 0,
  "topic": "topic-test"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": 400,
  "error_msg": "Bad Request"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": 403,
  "error_msg": "Forbidden"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
