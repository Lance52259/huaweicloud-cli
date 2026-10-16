# BatchDeleteAutopilotClusterTags

This API is used to delete resource tags from a cluster in batches.
> - This API is idempotent. If the key of the to-be-deleted tag does not exist, the tag will be deleted.

- Service: CCE (CCE)
- API Version: v3
- Request: `POST /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}/tags/delete`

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
    optional    string    body    **Definition**
    Tag key
    **Constraints**
    - The tag key cannot be an empty string and can contain a maximum of 128 characters.
    - Only letters, digits, and spaces in UTF-8 format are allowed.
    - The following special characters are allowed: _.:/=+-@
    - The tag key cannot start with **_sys_**.
    
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CCE BatchDeleteAutopilotClusterTags/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
