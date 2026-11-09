# ShowMqsInstanceTopicAccessPolicy

This API is used to query the permission of a topic.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/mqs/instances/{{instance_id}}/topics/{{topic_name}}/accesspolicy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --topic_name
    required    string    path    Topic name.
  --limit
    optional    string    query    Maximum number of records to be displayed on a page.
  --offset
    optional    string    query    Offset of the pagination query.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ShowMqsInstanceTopicAccessPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ShowMqsInstanceTopicAccessPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "topic_name": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ShowMqsInstanceTopicAccessPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    Topic name.
  operation
    string    Topic name.
  policies.[N].access_policy
    string    Permission type.
     - **all**: publish+subscribe
     - **pub**: publish
     -**sub**: subscribe
  policies.[N].app_name
    string    Application name.
  policies.[N].owner
    boolean    Whether the application is the one selected during topic creation.
  policies.[N].tag
    string    Tag corresponding to the permission type.
  policies.[N].user_name
    string    Application ID.
  size
    integer    Number of policies queried.
  total
    integer    Total number of policies.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "name": "topic-test",
  "operation": "topic-test",
  "policies": [
    {
      "access_policy": "pub",
      "app_name": "topic test",
      "owner": true,
      "tag": "11 || 22 || aa || bb",
      "user_name": "c5abd910-02b1-4bc4-b587-c3fe4c49dab9"
    }
  ],
  "size": 1,
  "total": 1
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
