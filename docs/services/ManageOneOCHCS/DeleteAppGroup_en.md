# DeleteAppGroup

Deleting Cards and Their Associations,Only users under the op_service domain can use this interface.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `DELETE /rest/mosmservice/v1/appgroup`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output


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
