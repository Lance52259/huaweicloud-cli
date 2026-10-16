# BatchDeleteCompositeHosts

This API is used to batch delete tenant domain names.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/composite-waf/hosts/batch-delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
    **Constraints**
    N/A
    **Range**
     - **0**: the default enterprise project.
     - **all_granted_eps**: all enterprise projects.
     - *A specific enterprise project ID*: Enter a maximum of 36 characters.
    
    **Default Value**
    0
  --host_ids.[N]
    optional    array<string>    body    **Definition**
    Domain ID array, which contains the unique IDs of the tenant domain names to be deleted in batches. The IDs can be obtained by calling the API for querying the tenant domain name list.
    **Constraints**
    N/A
    **Range**
    The elements in the array are strings. Each element corresponds to a domain name ID.
    **Default Value**
    N/A
  --keep_policy_enable
    optional    boolean    body    **Definition**
    Whether to retain the protection policy for a deleted domain name. **true**: The protection policy will be retained. **false**: The protection policy will not be retained.
    **Constraints**
    N/A
    **Range**
    Only **true** and **false** are supported.
    **Default Value**
    false
```

## Examples

1. Run `hcloud WAF BatchDeleteCompositeHosts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF BatchDeleteCompositeHosts --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "host_ids": [
      {}
    ],
    "keep_policy_enable": true
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud WAF BatchDeleteCompositeHosts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  host_ids.[N]
    array<string>    **Definition**
    Domain ID array, which contains the unique ID of each tenant domain name that has been deleted.
    **Constraints**
    N/A
    **Range**
    The elements in the array are strings, which correspond to the valid domain name IDs in the request body.
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "host_ids": [
    "210e84cea71c4eff96c31c334947d451"
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
