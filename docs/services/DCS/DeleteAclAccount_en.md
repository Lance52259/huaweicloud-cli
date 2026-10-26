# DeleteAclAccount

This API is used to delete a normal ACL account.

- Service: DCS (DCS)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/instances/{{instance_id}}/accounts/{{account_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --account_id
    required    string    path    ACL account ID.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud DCS DeleteAclAccount --cli-profile=profileName --project_id=value --account_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "DCS.4961",
  "error_msg": "Acl account request param invalid."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
