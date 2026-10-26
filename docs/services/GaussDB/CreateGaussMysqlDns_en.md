# CreateGaussMysqlDns

This API is used to apply for a private domain name.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/dns`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --dns_type
    required    string    body    Domain name type. Currently, only **private** is supported.
```

## Examples

```bash
hcloud GaussDB CreateGaussMysqlDns --cli-profile=profileName --project_id=value --instance_id=value --dns_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "d5169969-e391-482a-9755-042b2d83ed17"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
