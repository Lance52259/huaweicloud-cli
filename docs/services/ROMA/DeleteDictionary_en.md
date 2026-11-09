# DeleteDictionary

This API is used to delete a dictionary. When a dictionary is deleted, all its child dictionaries are deleted.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/instances/{{instance_id}}/dictionaries/{{dict_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dict_id
    required    string    path    Dictionary ID.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud ROMA DeleteDictionary --cli-profile=profileName --project_id=value --dict_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 403)

```json
{
  "error_code": "ROMA.00000101",
  "error_details": "some error details here",
  "error_msg": "error summary",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
