# ListConsumeGroupAccessPolicy

This API is used to query the list of users granted permissions for a consumer group.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/groups/{{group}}/accesspolicy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine
    required    string    path    **Definition**
    Message engine.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    rocketmq
  --group
    required    string    path    **Definition**
    Consumer group.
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
    N/A
  --offset
    optional    integer    query    **Definition**
    Offset, which is the position where the query starts. The value must be no less than 0.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RocketMQ ListConsumeGroupAccessPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ ListConsumeGroupAccessPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "engine": "value",
    "group": "value",
    "instance_id": "value",
    "project_id": "value"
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
hcloud RocketMQ ListConsumeGroupAccessPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  policies.[N].access_key
    string    **Definition**
    Username.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  policies.[N].white_remote_address
    string    **Definition**
    IP address whitelist.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  policies.[N].admin
    boolean    **Definition**
    Whether the user is an administrator.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  policies.[N].perm
    string    **Definition**
    User permissions.
    **Constraints**
    N/A
    **Range**
    - **PUB**: publish permission.
    - **SUB**: subscribe permission.
    - **PUB|SUB**: subscribe and publish permissions.
    - **DENY**: no permission.
    **Default Value**
    N/A
  total
    number    **Definition**
    Total number of users.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  name
    string    **Definition**
    Name of the topic or consumer group.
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
  "name": "test",
  "policies": {
    "access_key": "test_01",
    "admin": false,
    "perm": "PUB",
    "white_remote_address": ""
  },
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
