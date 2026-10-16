# BatchCreateOrDeleteResourceTags

This API is used to add or delete tags in batches for a specified resource. You can add a maximum of 10 tags to a resource.
The API is idempotent. When you are creating tags, if there are duplicate keys in the request body, an error is reported.
If a to-be-created tag has the same key as an existing tag, the tag will be created and overwrite the existing one.
During tag deletion, if some tags do not exist, the deletion is considered to be successful by default. The character set of the tags will not be checked.

- Service: SMN (SMN)
- API Version: v2
- Request: `POST /v2/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/action`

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
    required    string    path    Specifies the resource type. Possible values are:
    
    smn_topic: topic
    
    smn_sms: SMS
    
    smn_application: mobile push
  --action
    required    string    body    Specifies the operation to be performed. The value can be create or delete only.
  --tags.[N].key
    required    string    body    The tag key.
    
    - A key can contain a maximum of 128 Unicode characters.
    
    - The tag key cannot be left blank.
  --tags.[N].value
    required    string    body    The tag value.
    
    - Each tag value can contain a maximum of 256 Unicode characters.
```

## Examples

1. Run `hcloud SMN BatchCreateOrDeleteResourceTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMN BatchCreateOrDeleteResourceTags --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud SMN BatchCreateOrDeleteResourceTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
