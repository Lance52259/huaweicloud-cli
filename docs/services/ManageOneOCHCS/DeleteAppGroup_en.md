# DeleteAppGroup

Deleting Cards and Their Associations,Only users under the op_service domain can use this interface.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `DELETE /rest/mosmservice/v1/appgroup`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --appGroupId
    optional    integer    query    Group ID.
  --appGroupName
    optional    string    query    Group Name
  --appGroupType
    optional    string    query    Group Type
```

## Examples

```bash
hcloud ManageOneOCHCS DeleteAppGroup --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "appGroupId": "4429569661698229685",
  "appGroupName": "BBBBB"
}
```

## Common Error Codes

No built-in error code data for this service.
