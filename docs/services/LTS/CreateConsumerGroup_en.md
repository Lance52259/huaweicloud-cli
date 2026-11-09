# CreateConsumerGroup

Creating a Consumer Group

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/groups/{{group_id}}/streams/{{stream_id}}/consumer-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    Specifies the log group ID. For details about how to obtain the log group ID, see Obtaining a Project ID, Obtaining an Account ID, Log Group ID, and Log Stream ID.
    Default value: None
    Minimum Length: 36
    Maximum Length: 36
  --stream_id
    required    string    path    Log stream ID. For details about how to obtain the log stream ID, see Obtaining a Project ID, Obtaining an Account ID, Log Group ID, and Log Stream ID.
    Default value: None
    Minimum length: 36
    Maximum length: 36
  --consumer_group_name
    required    string    body    Name of the created consumer group.
  --create_time
    optional    integer    body    creation time
  --log_group_id
    optional    string    body    Log group ID
  --log_stream_id
    optional    string    body    Log Stream ID
  --project_id
    optional    string    body    project ID
  --timeout
    optional    integer    body    Timeout interval, in seconds.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS CreateConsumerGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS CreateConsumerGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "consumer_group_name": "test-2",
    "create_time": 1718847791023,
    "log_group_id": "0b1dbc7d-c0ee-4260-a3f6-0f4ed101f773",
    "log_stream_id": "37183f21-43f4-4ea1-a6f5-8f3d6e963eaa",
    "project_id": "2a473356cca5487f8373be891bffc1cf",
    "timeout": 300
  },
  "path": {
    "group_id": "value",
    "project_id": "value",
    "stream_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS CreateConsumerGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "consumer_group_name": "test-2",
  "create_time": 1718847791023,
  "log_group_id": "0b1dbc7d-c0ee-4260-a3f6-0f4ed101f773",
  "log_stream_id": "37183f21-43f4-4ea1-a6f5-8f3d6e963eaa",
  "project_id": "2a473356cca5487f8373be891bffc1cf",
  "timeout": 300
}
```
### Error response example (HTTP 400)

```json
{
  "message": {
    "code": "LTS.2450",
    "details": "Failed to create consumer group, the number of consumer groups exceeds the quota"
  }
}
```
### Error response example (HTTP 403)

```json
{
  "message": {
    "code": "LTS.2448",
    "details": "Failed to create consumer group"
  }
}
```
### Error response example (HTTP 500)

```json
{
  "message": {
    "code": "LTS.2448",
    "details": "Failed to create consumer group"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
