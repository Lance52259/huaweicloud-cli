# ListMessageTemplates

This API is used to query the template list by page. The list is sorted by template creation time in ascending order. You can specify offset and limit. If no template has been created, an empty list is returned. The parameters message_template_name and protocol are added.

- Service: SMN (SMN)
- API Version: v2
- Request: `GET /v2/{{project_id}}/notifications/message_template`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    The number ranges from 1 to 100 and is generally 10, 20, or 50. Specifies the number of resources returned on each page. The default number is 100.
  --message_template_name
    optional    string    query    Specifies the template name.
    
    Enter 1 to 64 characters, and start with a letter or digit. Only letters, digits, hyphens (-), and underscores (_) are allowed.
  --offset
    optional    integer    query    Specifies the offset. If the offset is an integer greater than 0 but less than the number of resources, all resources in excess of this offset will be queried. The default offset is 0.
  --protocol
    optional    string    query    Specifies the protocol supported by the template.
    
    The following protocols are supported:
    
    default
    
    email
    
    sms
    
    functionstage
    
    http and https
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMN ListMessageTemplates --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMN ListMessageTemplates --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "message_template_name": "value",
    "offset": 1,
    "protocol": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMN ListMessageTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID, which is unique.
  message_template_count
    integer    Specifies the number of returned templates.
  message_templates.[N].message_template_id
    string    Specifies the template ID.
  message_templates.[N].message_template_name
    string    Specifies the template name.
  message_templates.[N].protocol
    string    Specifies the protocol supported by the template.
    
    The following protocols are supported:
    
    email
    
    sms
    
    functionstage
    
    http and https
  message_templates.[N].tag_names.[N]
    array<string>    Specifies the variable list.
  message_templates.[N].create_time
    string    Specifies when the template was created. The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
  message_templates.[N].update_time
    string    Specifies the last time when the template was updated. The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "message_template_count": 3,
  "message_templates": [
    {
      "create_time": "2016-08-02T08:22:18Z",
      "message_template_id": "79227dfdf88d4e52a1820ca1eb411635",
      "message_template_name": "confirm_message",
      "protocol": "sms",
      "tag_names": [
        "topic_urn"
      ],
      "update_time": "2016-08-02T08:22:18Z"
    },
    {
      "create_time": "2016-08-02T08:22:19Z",
      "message_template_id": "ecf63465804a4b10a0573980be78ffba",
      "message_template_name": "confirm_message",
      "protocol": "email",
      "tag_names": [
        "topic_id"
      ],
      "update_time": "2016-08-02T08:22:19Z"
    },
    {
      "create_time": "2016-08-02T08:22:20Z",
      "message_template_id": "57ba8dcecda844878c5dd5815b65d10f",
      "message_template_name": "confirm_message",
      "protocol": "https",
      "tag_names": [
        "topic_id"
      ],
      "update_time": "2016-08-02T08:22:20Z"
    }
  ],
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
