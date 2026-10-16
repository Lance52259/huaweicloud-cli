# ShowBaselineWhiteList

This API is used to query a single baseline whitelist.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/baseline/whitelist`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    query    Baseline whitelist ID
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
hcloud HSS ShowBaselineWhiteList --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  rule_type
    string    Rule scope of the baseline check whitelist.
    - **specific_host**
    - **all_host**
  os_type
    string    Operating system for baseline check
    - Linux
    - Windows
  index_version
    string    ID of the baseline check item.
  check_type
    string    Name of the baseline to be checked.
  standard
    string    Standard type. Its value can be:
      - cn_standard: DJCP MLPS compliance standard
      - hw_standard: Cloud security practice standard
      - cis_standard: common security standard
  tag
    string    Check type of the check item in the baseline check.
    - Access control
    - Service configuration
  check_rule_name
    string    Name of the check item in the baseline check.
  host_id_list.[N]
    array<string>    Whitelisted host ID list
  description
    string    Baseline whitelist remarks
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "check_rule_name": "test",
  "check_type": "HCE1.1",
  "description": "Baseline whitelist A",
  "host_id_list": [
    "00bd5209-d8df-43af-bf91-5c0cfc965a1a",
    "00bd5209-d8df-43af-bf91-5c0cfc965a1b",
    "00bd5209-d8df-43af-bf91-5c0cfc965a1c"
  ],
  "index_version": "4.1",
  "os_type": "Linux",
  "rule_type": "specific_host",
  "standard": "cn_standard",
  "tag": "Access control"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
