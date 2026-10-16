# UpdatePrivateBucketAccess

This API is used to modify the status of private bucket retrieval.

- Service: CDN (CDN)
- API Version: v1
- Request: `PUT /v1.0/cdn/domains/{{domain_id}}/private-bucket-access`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Domain name ID.
  --enterprise_project_id
    optional    string    query    Enterprise project that the domain name to be modified belongs to. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
  --status
    optional    boolean    body    Specifies whether private bucket retrieval is enabled. Possible values: **true** (enabled) and **false** (disabled).
```

## Examples

```bash
hcloud CDN UpdatePrivateBucketAccess/v1 --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    boolean    Specifies whether private bucket retrieval is enabled. Possible values: **true** (enabled) and **false** (disabled).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": false
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
