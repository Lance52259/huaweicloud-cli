# DeleteAuthorizations

This API is used to delete the authorization of a specified user or all users. 
This API applies to the following scenarios: When the access permission of a specified user needs to be revoked or the authorization of all users needs to be cleared during system maintenance, the administrator can use this API to do so. Before using this API, the administrator must have the permission to delete the authorization and specify the user whose authorization is to be deleted or delete the authorization of all users. After the deletion is complete, the authorization of the specified user will be removed, or the authorization of all users will be cleared. Users cannot access related functions. If the user does not exist, the administrator does not have the operation permission, or the system detects that there is no administrator permission during authorization deletion of all users, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `DELETE /v2/{{project_id}}/authorizations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --user_id
    optional    string    query    **Definition**: User ID. If this parameter is set to **all**, the authorization of all IAM users will be deleted.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts DeleteAuthorizations --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "true"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
