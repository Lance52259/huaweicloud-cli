# CreateServiceLinkedAgencyV5

This API is used to create a service-linked agency.

- Service: IAM (IAM)
- API Version: v5
- Request: `PUT /v5/service-linked-agencies`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --service_principal
    required    string    body    Service principal, which starts with **service.** and is followed by a string of 1 to 56 characters containing only letters, digits, and hyphens (-).
  --description
    optional    string    body    Description of a service-linked agency. The value cannot contain the following special characters: @#%&<>\\$^*
```

## Examples

```bash
hcloud IAM CreateServiceLinkedAgencyV5/v5 --cli-profile=profileName --service_principal=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "agency": {
    "agency_id": "id",
    "agency_name": "name",
    "created_at": "2023-09-11T10:13:25.414Z",
    "description": "description",
    "max_session_duration": 3600,
    "path": "service-linked-agency/service.xxx/",
    "trust_domain_id": null,
    "trust_domain_name": null,
    "trust_policy": "{\"Version\":\"5.0\",\"Statement\":[{\"Action\":[\"sts:agencies:assume\",\"sts::tagSession\",\"sts::setSourceIdentity\"],\"Effect\":\"Allow\",\"Principal\":{\"Service\":[\"service.xxx\"]}}]}",
    "urn": "iam::accountid:agency:service-linked-agency/service.xxx/name"
  }
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 409)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
