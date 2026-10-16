# ShowClusterUri

This API is used to obtain the URL of the cryptographic service management page.
> The URL has a validity period. After the URL expires, you cannot switch to the management page. In this case, you need to obtain the URL again.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dew/cpcs/cluster/{{cluster_id}}/uri`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cryptographic cluster ID.
```

## Examples

```bash
hcloud CPCS ShowClusterUri --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  uri
    string    Cluster service management access URL.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "uri": "https://52.160.112.119:8866/cpcs/login?authorizeCode=6c44bea9261f4165bbef699377f9146f\u0026tenantName=user111\u0026userName=TENANT_OPERATOR_909ed38bf47f4cef95e9aeeb17940f48\u0026regionName=cn-up86-0127\u0026backUrl=https%3A%2F%2Fconsole.shengjibeta.com%2Fdew%2F%3Fregion%3Dcn-up86-0127%23%2Fdew%2Fcpcs%2Foverview\u0026signature=-MFyOa2xWEV9LwvzGztPRhUpmvEvIMEygDOqoi8fD7xSRYtyX9oRjbbPXKG9Sh38K6ARSUBkjzt_9L46GgzPuw"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
