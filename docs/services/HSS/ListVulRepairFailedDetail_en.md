# ListVulRepairFailedDetail

This API is used to query vulnerability fix failure information.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vulnerability/{{host_id}}/fail-detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id
    required    string    path    **Definition**
    Host ID.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 256 characters
    
    **Default Value**
    N/A
  --vul_id
    required    string    query    **Definition**
    Vulnerability ID.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 256 characters
    
    **Default Value**
    N/A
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
```

## Examples

```bash
hcloud HSS ListVulRepairFailedDetail --cli-profile=profileName --project_id=value --host_id=value --vul_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].software
    string    **Definition**
    Software name.
    **Range**
    The value can contain 1 to 512 characters.
  data_list.[N].reason
    string    **Definition**
    Vulnerability fixing failure cause details.
    **Range**
    The value can contain 0 to 65,535 characters.
  data_list.[N].reason_description
    string    **Definition**
    Vulnerability fixing failure cause description.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].reason_describtion
    string    **Definition**
    Reason for the vulnerability fixing failure, which has been discarded.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].reason_solution
    string    **Definition**
    Solution description.
    **Range**
    The value can contain 0 to 65,535 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "reason": "Cannot download repomd.xml: Cannot download repodata/repomd.xml: All mirrors were tried",
      "reason_solution": "Ensure that the server can access the official image sources or other sources.",
      "software": "libsepol"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
