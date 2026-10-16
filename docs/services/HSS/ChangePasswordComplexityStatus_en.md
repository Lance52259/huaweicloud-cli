# ChangePasswordComplexityStatus

This API is used to ignore or cancel the ignorance of servers that fail the password complexity check.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/baseline/password-complexity/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    query    Action type. The options are as follows**:
      - **ignore**: Ignore the servers that fail the password complexity check.
      - **unignore**: Unignore the servers that fail the password complexity check.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --host_ids.[N]
    optional    array<string>    body    Server ID list. If **operate_all** is set to **true**, the **host_ids** parameter is not processed.
  --operate_all
    optional    boolean    body    Whether the operation is a full operation. A maximum of 1,000 hosts can be processed at a time.
```

## Examples

1. Run `hcloud HSS ChangePasswordComplexityStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ChangePasswordComplexityStatus --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "host_ids": [
      {}
    ],
    "operate_all": true
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "action": "value",
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS ChangePasswordComplexityStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
