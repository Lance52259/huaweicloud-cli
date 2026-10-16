# ListLockedStatus

While a pay-per-use protection quota is being changed to yearly/monthly billing, the quota is locked. The billing mode cannot be changed to yearly/monthly for a locked quota. You can use this API to query the locking status of the server quota.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/resources/{{resource_id}}/locked-status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    **Definition**
    Resource ID of the server security protection quota.
    **Constraints**
    Only the locking status of the protection quota resources under a project ID or enterprise project ID can be queried.
    **Range**
    Length: 1 to 64 characters
    
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
```

## Examples

```bash
hcloud HSS ListLockedStatus --cli-profile=profileName --project_id=value --resource_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  locked_status
    boolean    **Definition**
    Lock status of the server security protection quota.
    **Range**
    - **true**: The protection quota is locked and cannot be changed from pay-per-use to yearly/monthly.
    - **false**: The protection quota is not locked. You can change the billing mode from pay-per-use to yearly/monthly.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "locked_status": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
