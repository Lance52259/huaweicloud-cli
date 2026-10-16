# ListMessageTemplateDetails

This API is used to query template details, including the template content.

- Service: SMN (SMN)
- API Version: v2
- Request: `GET /v2/{{project_id}}/notifications/message_template/{{message_template_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --message_template_id
    required    string    path    Specifies the unique resource ID of a template. To obtain the ID, see [Querying Message Templates](ListMessageTemplates.xml).
```

## Examples

```bash
hcloud SMN ListMessageTemplateDetails --cli-profile=profileName --project_id=value --message_template_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  message_template_id
    string    Specifies the template ID.
  message_template_name
    string    Specifies the template name.
  protocol
    string    Specifies the protocol supported by the template.
    
    The following protocols are supported:
    
    default
    
    email
    
    sms
    
    functionstage
    
    http and https
  tag_names.[N]
    array<string>    Specifies the variable list.
    
    The variable name will be quoted in braces ({}) in the template. When you use a template to send messages, you can replace the variable with any content.
  create_time
    string    Specifies when the template was created. The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
  update_time
    string    Specifies the last time when the template was updated. The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
  content
    string    Specifies the template content.
  request_id
    string    Specifies the request ID, which is unique.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "content": "(1/24)You are invited to subscribe to topic({topic_id_id4}). Click the following URL to confirm subscription:(If you do not want to subscribe to this topic, ignore this message.)",
  "create_time": "2016-08-02T08:22:20Z",
  "message_template_id": "57ba8dcecda844878c5dd5815b65d10f",
  "message_template_name": "confirm_message",
  "protocol": "https",
  "request_id": "ba79ca8f794f4f50985ce7b98a401b47",
  "tag_names": [
    "topic_id_id4"
  ],
  "update_time": "2016-08-02T08:22:25Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
