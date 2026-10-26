# ListInstanceConsumerGroups

This API is used to query the consumer group list.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --group
    optional    string    query    **Definition**
    Consumer group name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records to query.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset where the query starts.
    **Constraints**
    N/A
    **Range**
    ≥ 0
    **Default value**
    0
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RocketMQ ListInstanceConsumerGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ ListInstanceConsumerGroups --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "group": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RocketMQ ListInstanceConsumerGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    number    **Definition**
    Total number of consumer groups.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  groups.[N].enabled
    boolean    **Definition**
    Whether consumption is allowed.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  groups.[N].broadcast
    boolean    **Definition**
    Whether to enable broadcast.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  groups.[N].brokers.[N]
    array<string>    **Definition**
    List of associated brokers.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  groups.[N].name
    string    **Definition**
    Consumer group name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  groups.[N].group_desc
    string    **Definition**
    Consumer group description.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  groups.[N].retry_max_time
    integer    **Definition**
    Maximum number of retries.
    **Constraints**
    N/A
    **Range**
    1–16
    **Default Value**
    N/A
  groups.[N].created_at
    integer    **Definition**
    Creation time.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  groups.[N].permissions.[N]
    array<string>    **Definition**
    Permission set.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  groups.[N].consume_orderly
    boolean    **Definition**
    Whether orderly consumption is enabled.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  groups.[N].group_online
    boolean    **Definition**
    Whether the consumer group is online.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  groups.[N].topic_subscription_count
    integer    **Definition**
    Number of topic subscriptions.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  max
    integer    **Definition**
    Maximum number of consumer groups that can be created.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  remaining
    integer    **Definition**
    Remaining number of consumer groups that can be created.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  next_offset
    integer    **Definition**
    Offset of the next page.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  previous_offset
    integer    **Definition**
    Offset of the previous page.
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
  "groups": [
    {
      "broadcast": false,
      "brokers": [
        "broker-0"
      ],
      "enabled": true,
      "group_desc": "Consumer group description.",
      "group_online": false,
      "name": "group1",
      "retry_max_time": 16,
      "topic_subscription_count": 1
    }
  ],
  "max": 0,
  "next_offset": 0,
  "previous_offset": 0,
  "remaining": 0,
  "total": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
