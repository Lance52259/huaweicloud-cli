# ListTopicsWithAssociatedResources

This API is used to query the topic list along with their associated resources. The associated resources will grow as the service expands. By default, topics are sorted by creation time in descending order. You can specify **offset** and **limit** for pagination query. If no topic is found, an empty list is returned.

- Service: SMN (SMN)
- API Version: v2
- Request: `GET /v2/{{project_id}}/notifications/topics-with-associated-resources`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    The enterprise project ID.
  --fuzzy_display_name
    optional    string    query    The topic display name to retrieve. Fuzzy matching is applied. The display name cannot exceed 192 bytes.
  --fuzzy_name
    optional    string    query    The topic name to retrieve. Fuzzy matching is applied.
  --limit
    optional    integer    query    The maximum number of records in each query.
    
    Value range: 1 to 100. Generally, the value is **10**, **20**, or **50**. Function description: The number of resources returned on each page. Default value: **100**.
  --name
    optional    string    query    The topic name to retrieve. Exact matching is applied.
  --offset
    optional    integer    query    The query offset.
    
    If the offset is an integer greater than 0 but less than the total number of resources, all resources in excess of this offset will be queried. The default offset is **0**.
  --topic_id
    optional    string    query    The topic ID to retrieve. Exact matching is applied.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMN ListTopicsWithAssociatedResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMN ListTopicsWithAssociatedResources --skeleton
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
hcloud SMN ListTopicsWithAssociatedResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    The unique request ID.
  topic_count
    integer    The number of returned topics. No matter what you have set for **offset** and **limit** in the request, this API always returns the total number of topics in your account.
  topics.[N].topic_urn
    string    The unique resource identifier of a topic.
  topics.[N].name
    string    The topic name.
  topics.[N].display_name
    string    The topic display name, which will be the name of an email sender.
  topics.[N].push_policy
    integer    The message push policy. This attribute is not modifiable. **0** indicates that the message fails to be sent and is retained in the failure queue. **1** indicates that the message that fails to be sent is discarded.
  topics.[N].enterprise_project_id
    string    The enterprise project ID.
  topics.[N].topic_id
    string    The topic ID.
  topics.[N].create_time
    string    The creation time. It is a UTC time in *YYYY-MM-DDTHH:MM:SSZ* format.
  topics.[N].update_time
    string    The update time. It is a UTC time in *YYYY-MM-DDTHH:MM:SSZ* format.
  topics.[N].tags.[N].key
    string    The tag key.
    
    - A key can contain a maximum of 128 Unicode characters.
    
    - The tag key cannot be left blank.
  topics.[N].tags.[N].value
    string    The tag value.
    
    - Each tag value can contain a maximum of 256 Unicode characters.
  topics.[N].attributes.access_policy
    string    The access policy of a topic.
  topics.[N].attributes.create_time
    string    The time when the topic access policy was created. It is a UTC time in *YYYY-MM-DDTHH:MM:SSZ* format.
  topics.[N].attributes.update_time
    string    The time when the topic access policy was updated. It is a UTC time in *YYYY-MM-DDTHH:MM:SSZ* format.
  topics.[N].logtanks.[N].id
    string    Specifies the resource identifier of the cloud log, which is unique.
  topics.[N].logtanks.[N].log_group_id
    string    Specifies the LTS log group ID.
  topics.[N].logtanks.[N].log_stream_id
    string    Specifies the LTS log stream ID.
  topics.[N].logtanks.[N].create_time
    string    Specifies the creation time. The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
  topics.[N].logtanks.[N].update_time
    string    Specifies the update time. The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085",
  "topic_count": 1,
  "topics": [
    {
      "attributes": {
        "access_policy": "{\"Version\":\"2016-09-07\",\"Id\":\"__default_policy_ID\",\"Statement\":[{\"Sid\":\"__user_pub_0\",\"Effect\":\"Allow\",\"Principal\":[{\"CSP\":[\"urn:csp:iam::93dc1b4697ac493d9b7d089569f86b32:root\"]}],\"Action\":[\"SMN:Publish\",\"SMN:QueryTopicDetail\"],\"Resource\":\"urn:smn:regionId:8bad8a40e0f7462f8c1676e3f93a8183:aaa\"},{\"Sid\":\"__org_path_pub_0\",\"Effect\":\"Allow\",\"Principal\":{\"OrgPath\":[\"o-bf966fe82ebb4d35d68b791729228788/r-001ebf32880a13eabfc8e1c37eee3ae9/ou-0dbfffe92fd92ddb35feff9b4079459c\"]},\"Action\":[\"SMN:Publish\",\"SMN:QueryTopicDetail\"],\"Resource\":\"urn:smn:regionId:8bad8a40e0f7462f8c1676e3f93a8183:aaa\"},{\"Sid\":\"__service_pub_0\",\"Effect\":\"Allow\",\"Principal\":{\"Service\":[\"obs\"]},\"Action\":[\"SMN:Publish\",\"SMN:QueryTopicDetail\"],\"Resource\":\"urn:smn:regionId:8bad8a40e0f7462f8c1676e3f93a8183:aaa\"}]}",
        "create_time": "2016-08-01T02:16:38",
        "update_time": "2016-08-01T02:16:38"
      },
      "create_time": "2016-08-02T08:22:18Z",
      "display_name": "testtest",
      "enterprise_project_id": "0",
      "logtanks": [
        {
          "create_time": "2022-10-10T09:00:00Z",
          "id": "4ea80c8a68b840e19b4efd3a8f0d62ed",
          "log_group_id": "d1b6c352-ee45-4196-9230-c74b7894e356",
          "log_stream_id": "114960b4-1c26-48dd-93c2-4caae24aec49",
          "update_time": "2022-10-10T09:00:00Z"
        }
      ],
      "name": "test_topic_v1",
      "push_policy": 0,
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "key2",
          "value": "value3"
        }
      ],
      "topic_id": "84698185946d44d08431aa441d8e2cf2",
      "topic_urn": "urn:smn:regionId:8bad8a40e0f7462f8c1676e3f93a8183:test_topic_v2",
      "update_time": "2016-08-02T08:22:18Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
