# ListTopics

This API is used to query topics by page. The topics are sorted by creation time in descending order. You can specify offset and limit. If no topic has been created, an empty list is returned.

- Service: SMN (SMN)
- API Version: v2
- Request: `GET /v2/{{project_id}}/notifications/topics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    Specifies the enterprise project ID.
  --fuzzy_display_name
    optional    string    query    Specifies the display name of the topic to be searched. Fuzzy matching is used. The display name cannot exceed 192 bytes.
  --fuzzy_name
    optional    string    query    Specifies the name of the topic to be searched. Fuzzy matching is used.
  --limit
    optional    integer    query    Specifies the maximum number of records in each query.
    
    The number ranges from 1 to 100 and is generally 10, 20, or 50. Specifies the number of resources returned on each page. The default number is 100.
  --name
    optional    string    query    Specifies the name of the topic to be searched for, which must be fully matched.
  --offset
    optional    integer    query    Specifies the offset.
    
    If the offset is an integer greater than 0 but less than the number of resources, all resources in excess of this offset will be queried. The default offset is 0.
  --topic_id
    optional    string    query    Specifies the topic ID for exact search.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMN ListTopics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMN ListTopics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fuzzy_display_name": "value",
    "fuzzy_name": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "topic_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMN ListTopics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID, which is unique.
  topic_count
    integer    Specifies the number of returned topics. No matter what offset and limit values you have set in the request, this API always returns the total number of topics in your account.
  topics.[N].topic_urn
    string    Specifies the resource identifier of the topic, which is unique.
  topics.[N].name
    string    Specifies the topic name.
  topics.[N].display_name
    string    Specifies the topic display name, which is presented as the name of the email sender in email messages.
  topics.[N].push_policy
    integer    Specifies the message push policy. 0 indicates that the message sending fails and the message is cached in the queue. 1 indicates that the failed message is discarded.
  topics.[N].enterprise_project_id
    string    Specifies the enterprise project ID.
  topics.[N].topic_id
    string    Specifies the topic ID.
  topics.[N].create_time
    string    Specifies when the topic is created. The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
  topics.[N].update_time
    string    Specifies when the topic was updated. The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085",
  "topic_count": 1,
  "topics": [
    {
      "create_time": "2016-08-02T08:22:18Z",
      "display_name": "testtest",
      "enterprise_project_id": "0",
      "name": "test_topic_v1",
      "push_policy": 0,
      "topic_id": "84698185946d44d08431aa441d8e2cf2",
      "topic_urn": "urn:smn:regionId:8bad8a40e0f7462f8c1676e3f93a8183:test_topic_v2",
      "update_time": "2016-08-02T08:22:18Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
