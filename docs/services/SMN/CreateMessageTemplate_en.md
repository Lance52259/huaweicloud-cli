# CreateMessageTemplate

This API is used to create a message template for quick message sending and reduced request data volume.
By default, a user can create a maximum of 100 message templates. However, in rare high-concurrency scenarios, extra templates may be successfully created.

- Service: SMN (SMN)
- API Version: v2
- Request: `POST /v2/{{project_id}}/notifications/message_template`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --content
    required    string    body    Specifies the template content, which supports plain text only. The template content cannot be left blank or larger than 256 KB.
  --message_template_name
    required    string    body    Specifies the template name. Enter 1 to 64 characters, and start with a letter or digit. Only letters, digits, hyphens (-), and underscores (_) are allowed.
  --protocol
    optional    string    body    Specifies the protocol supported by the template.
    
    The following protocols are supported:
    
    default
    
    email
    
    sms
    
    functionstage
    
    http and https
```

## Examples

```bash
hcloud SMN CreateMessageTemplate --cli-profile=profileName --project_id=value --content=value --message_template_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    Specifies the request ID, which is unique.
  message_template_id
    string    Specifies the resource identifier of the template, which is unique.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "message_template_id": "57ba8dcecda844878c5dd5815b65d10f",
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
