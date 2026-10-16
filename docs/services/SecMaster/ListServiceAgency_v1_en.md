# ListServiceAgency

check service linked agency

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/agency`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
```

## Examples

```bash
hcloud SecMaster ListServiceAgency/v1 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  create_agency
    boolean    Whether a cloud service agency has been created for the current account.
  role_descriptions.[N].id
    string    Role ID.
  role_descriptions.[N].display_name
    string    Role name.
  role_descriptions.[N].role_description
    string    Role description.
  role_descriptions.[N].description
    string    Description.
  role_descriptions.[N].scope
    string    Role scope.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_agency": true,
  "role_descriptions": ""
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "csb.00180004",
  "error_msg": "Do not have the permission to query agency details. Ask the administrator to add the iam:agencies:getAgency permission."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "csb.00180001",
  "error_msg": "The system is busy. Please try again later."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
