# ShowAuditLogDownloadLink

This API is used to obtain links for downloading audit logs.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/audit-log-link`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Instance ID, which uniquely identifies an instance.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --ids.[N]
    required    array<string>    body    **Definition**
    
    List of audit log IDs.
    
    **Constraints**
    
    A maximum of 50 audit log IDs are allowed in the list.
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
```

## Examples

1. Run `hcloud GaussDB ShowAuditLogDownloadLink --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowAuditLogDownloadLink --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "ids": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB ShowAuditLogDownloadLink --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  links.[N]
    array<string>    **Definition**
    
    List of audit log download links. The links are valid for 5 minutes.
    
    **Range**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "links": [
    "https://obs.domainname.com/rdsbucket.username.1/xxxxxx",
    "https://obs.domainname.com/rdsbucket.username.2/xxxxxx"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
