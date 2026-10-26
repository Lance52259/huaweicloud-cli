# DeleteOrganizationalUnit

This API is used to delete an OU from the root or another OU. Before deleting an OU, you must remove all member accounts from the OU or move them to another OU, and also remove the child OUs from the OU. This API can be called only from the organization's management account.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `DELETE /v1/organizations/organizational-units/{{organizational_unit_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --organizational_unit_id
    required    string    path    Unique ID of an OU.
```

## Examples

```bash
hcloud Organizations DeleteOrganizationalUnit --cli-profile=profileName --organizational_unit_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
