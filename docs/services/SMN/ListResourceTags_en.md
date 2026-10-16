# ListResourceTags

This API is used to query tags of a specified resource.

- Service: SMN (SMN)
- API Version: v2
- Request: `GET /v2/{{project_id}}/{{resource_type}}/{{resource_id}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    Specifies the resource ID.
    
    To obtain the value of resource_id, perform the following steps:
    
    When resource_type is set to smn_topic:
    Add X-SMN-RESOURCEID-TYPE=name in the request header and set the resource ID to the topic name.
    Call the GetResourceInstances API to obtain the resource ID.
    If you set resource_type to smn_sms, the resource ID is the signature ID, which can be obtained on the console.
  --resource_type
    required    string    path    Specifies the resource type.
    The type can be the following:
    smn_topic: topic
    smn_sms: SMS
    smn_application: mobile push
```

## Examples

```bash
hcloud SMN ListResourceTags --cli-profile=profileName --project_id=value --resource_id=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    The tag key.
    
    - A key can contain a maximum of 128 Unicode characters.
    
    - The tag key cannot be left blank.
  tags.[N].value
    string    The tag value.
    
    - Each tag value can contain a maximum of 256 Unicode characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "key1",
      "value": "value1"
    },
    {
      "key": "key2",
      "value": "value3"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
