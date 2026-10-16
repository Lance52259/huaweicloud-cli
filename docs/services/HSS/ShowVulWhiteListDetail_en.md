# ShowVulWhiteListDetail

This API is used to query details about a vulnerability whitelist.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vulnerability/white-list/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**
    Vulnerability Whitelist ID
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 256 characters.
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
hcloud HSS ShowVulWhiteListDetail --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**
    Whitelist ID.
    **Range**
    The value contains 0 to 256 characters.
  vul_id
    string    **Definition**
    Vulnerability ID.
    **Range**
    The value contains 0 to 256 characters.
  vul_name
    string    **Definition**
    Vulnerability name.
    **Range**
    The value contains 0 to 256 characters.
  vul_type
    string    **Definition**
    Vulnerability type.
    **Range**
      - **linux_vul**: Linux vulnerabilities
      - **windows_vul**: Windows vulnerabilities
      - **web_cms**: Web-CMS vulnerabilities
      - **app_vul**: application vulnerabilities
  cves.[N].cve_id
    string    **Definition**
    cve id
    **Range**
    The value contains 0 to 256 characters.
  cves.[N].cvss
    number    **Definition**
    CVSS score of CVE
    **Range**
    Minimum value:0; maximum value: 10
  rule_type
    string    **Definition**
    Whitelist rule type.
    **Range**
    - all_host: The whitelist applies to all servers.
    - specific_host: The whitelist is applied to a specified server.
  hosts.[N].host_id
    string    **Definition**
    Server ID
    **Range**
    The value can contain 0 to 128 characters.
  hosts.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 0 to 128 characters.
  description
    string    **Definition**
    Description of a whitelist
    **Range**
    Length: 0 to 1,000 characters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cves": [
    {
      "cve_id": "CVE-2024-25629",
      "cvss": 4.4
    }
  ],
  "description": "description",
  "hosts": [
    {
      "host_id": "a987f9f5-85a1-4c79-b023-41188b5e1cb3",
      "host_name": "30074191-hss-Do not move"
    }
  ],
  "id": "57d20b3f-154c-4f21-abf0-473b7426aead",
  "rule_type": "specific_host",
  "vul_id": "EulerOS-SA-2024-2900",
  "vul_name": "EulerOS-SA-2024-2900 c-ares security update",
  "vul_type": "linux_vul"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
