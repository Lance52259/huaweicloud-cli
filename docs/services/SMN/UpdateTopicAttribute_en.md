# UpdateTopicAttribute

This API is used to update a topic policy.

- Service: SMN (SMN)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/notifications/topics/{{topic_urn}}/attributes/{{name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    path    Specifies the topic policy name.Only specified policy names are supported. For details, see [Topic Attribute List](smn_api_a1000.xml).
  --topic_urn
    required    string    path    Specifies the resource identifier of the topic, which is unique. To obtain the resource identifier, see [Querying Topics](smn_api_51004.xml).
  --value
    required    string    body    1. If you set name to access_policy, value is the topic attribute, and the maximum length of value is 30 KB.
    
    2. If you set name to introduction, value is the topic introduction, and the maximum length of value is 120 bytes.
```

## Examples

```bash
hcloud SMN UpdateTopicAttribute --cli-profile=profileName --project_id=value --name=value --topic_urn=value --value=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID, which is unique.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "6837531fd3f54550927b930180a706bf"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
