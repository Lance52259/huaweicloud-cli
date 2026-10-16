# BatchCreateAutopilotClusterTags

This API is used to add resource tags to a cluster in batches.
> - Each cluster supports a maximum of 20 resource tags.
> - This API is idempotent. If the to-be-added tag has the same key and value as an existing tag, the tag will be added. If the to-be-added tag has the same key but different value as an existing tag, the tag will overwrite the existing one.

- Service: CCE (CCE)
- API Version: v3
- Request: `POST /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}/tags/create`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --tags.[N].key
    optional    string    body    **Details**: 
    Key 
    **Constraints**: 
    None 
    **Options**: 
    - The value cannot be empty and cannot start or end with spaces. A maximum of 128 characters is supported. 
    - The value can contain letters, digits, and spaces in UTF-8 format. 
    - The value can contain the following special characters: _.:=+-@ 
    - The value cannot start with **\_sys\_**. 
    
    **Default value**: 
    N/A
  --tags.[N].value
    optional    string    body    Value.
    - Can be null but not the default. Max characters: 255.
    - Use letters, digits, and spaces in UTF-8 format.
    - Can contain the following special characters: **_.:/=+-@**.
```

## Examples

```bash
hcloud CCE BatchCreateAutopilotClusterTags/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
