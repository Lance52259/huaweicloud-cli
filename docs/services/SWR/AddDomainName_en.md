# AddDomainName

Add a domain

- Service: SWR (SWR)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/domainname`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise repository instance ID
  --certificate_id
    required    string    body    Certificate ID of the SCM service
  --domain_name
    required    string    body    Domain name, consisting only of letters, digits, hyphens, and asterisks. The asterisk can only be at the beginning, hyphens cannot be at the start or end, must contain at least two segments, each segment not exceeding 63 characters, segments separated by dots, and the total length not exceeding 100 characters. For example: example.com or *example.com.
```

## Examples

```bash
hcloud SWR AddDomainName --cli-profile=profileName --project_id=value --instance_id=value --certificate_id=value --domain_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  domain_name_info.uid
    string    Domain ID
  domain_name_info.domain_id
    string    Tenant ID
  domain_name_info.project_id
    string    Project ID
  domain_name_info.instance_id
    string    Instance ID
  domain_name_info.type
    string    Domain type (default/custom)
  domain_name_info.domain_name
    string    Domain name, consisting only of letters, digits, hyphens, and asterisks. The asterisk can only be at the beginning, hyphens cannot be at the start or end, must contain at least two segments, each segment not exceeding 63 characters, segments separated by dots, and the total length not exceeding 100 characters. For example: example.com or *example.com.
  domain_name_info.certificate_id
    string    Certificate ID of the SCM service
  domain_name_info.created_at
    string    Time when the domain was added
  domain_name_info.updated_at
    string    Time when the domain was updated
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "domain_name_info": {
    "certificate_id": "scs17",
    "created_at": "2025-05-22T20:28:30.467856+08:00",
    "domain_id": "xxxx",
    "domain_name": "test.myhuaweicloud.com",
    "instance_id": "f33480c6-3174-11f0-a271-0255ac1018a6",
    "project_id": "xxxx",
    "type": "custom",
    "uid": "42892305-c7a8-4206-9b94-ad5e47aaca15",
    "updated_at": "2025-05-22T20:28:30.467857+08:00"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
