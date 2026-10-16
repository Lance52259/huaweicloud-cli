# GetResourceTags

This API is used to obtain resource tags.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /cce/v1/{{project_id}}/{{resource_type}}/{{resource_id}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    **Definition** 
    Resource ID, for example, cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml). 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --resource_type
    required    string    path    **Definition** 
    Resource type 
    **Constraints** 
    N/A 
    **Range** 
    - **cce-cluster**: cluster 
    
    **Default Value** 
    N/A
```

## Examples

```bash
hcloud CCE GetResourceTags/v3 --cli-profile=profileName --project_id=value --resource_id=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    **Details**: 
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
  tags.[N].value
    string    Value.
    - Can be null but not the default. Max characters: 255.
    - Use letters, digits, and spaces in UTF-8 format.
    - Can contain the following special characters: **_.:/=+-@**.
  sys_tags.[N].key
    string    **Details**: 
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
  sys_tags.[N].value
    string    Value.
    - Can be null but not the default. Max characters: 255.
    - Use letters, digits, and spaces in UTF-8 format.
    - Can contain the following special characters: **_.:/=+-@**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sys_tags": [
    {
      "key": "key2",
      "value": "value2"
    }
  ],
  "tags": [
    {
      "key": "key1",
      "value": "value1"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
