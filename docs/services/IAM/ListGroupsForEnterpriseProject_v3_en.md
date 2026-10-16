# ListGroupsForEnterpriseProject

This API is used to query the user groups associated with a specified enterprise project.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3.0/OS-PERMISSION/enterprise-projects/{{enterprise_project_id}}/groups`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --enterprise_project_id
    required    string    path    ID of the enterprise project to be queried.
```

## Examples

```bash
hcloud IAM ListGroupsForEnterpriseProject/v3 --cli-profile=profileName --enterprise_project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  groups.[N].createTime
    integer    Time when the user group was created.
  groups.[N].description
    string    User group description.
  groups.[N].domainId
    string    Account ID.
  groups.[N].id
    string    User group ID.
  groups.[N].name
    string    User group name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "groups": [
    {
      "createTime": 1552093271000,
      "description": null,
      "domainId": "dc7f62ae236c47b8836014c16d64db91",
      "id": "e6bde2403bda43e2813a1a684896342b",
      "name": "auth"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "IAM.0007",
  "error_msg": "Request parameter %(key)s is invalid."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "IAM.0001",
  "error_msg": "The request you have made requires authentication."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "IAM.0002",
  "error_msg": "You are not authorized to perform the requested action."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "IAM.0004",
  "error_msg": "Could not find domain: dda1a8-8602-45a8-8145-393af4c950dd."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
