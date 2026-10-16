# ListGrants

Grants List

- Service: CSMS (CSMS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/csms/grants`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    query    Resource id
```

## Examples

```bash
hcloud CSMS ListGrants --cli-profile=profileName --project_id=value --resource_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    Grant id, which exists when resource is granted to an individual
  data.name
    string    Grant name
  data.type
    string    Grantee type(SECRET, GROUP)
  data.grantee_user.[N].user_id
    string    Resource id
  data.grantee_user.[N].user_name
    string    User name
  data.grantee_user.[N].create_time
    integer    Creation time
  data.grantee_user.[N].validity_time
    integer    Validity time
  data.create_time
    integer    Creation time
  data.update_time
    integer    Update time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "create_time": "2022-11-09 16:37:24",
    "grantee_user": [
      {
        "create_time": "2022-11-09 16:37:24",
        "user_id": "111",
        "user_name": "null",
        "validity_time": null
      }
    ],
    "id": "43d643d2-95ec-4b0f-8020-a84f3ce931cc",
    "update_time": "2022-11-09 16:37:24"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
