# ShowCommonPort

Check details about a port. Example: Local port: 80. Type: TCP. Risk level: normal. Port description: It is usually used for Secure Shell (SSH) remote login, secure login, file transfer (via SCP and SFTP), and port redirection.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/common-port-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --category
    required    string    query    **Definition**
    Asset Type
    **Constraints**
    N/A
    **Range**
    - **host**: server asset
    - **container**: container asset
    **Default Value**
    host
  --port
    required    integer    query    **Definition**
    Port number.
    **Constraints**
    N/A
    **Range**
    Minimum value: **1**. Maximum value: **65535**.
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
hcloud HSS ShowCommonPort --cli-profile=profileName --project_id=value --category=value --port=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  port
    integer    **Definition**
    Port Number
    **Range**
    Minimum value: **1**. Maximum value: **65535**.
  type
    string    **Definition**
    Port Type
    **Range**
    TCP: TCP protocol
    UDP: UDP protocol
    - TCP6: TCP6 protocol
    - UDP6: UDP6 protocol
  status
    string    **Definition**
    Status.
    **Range**
    - **normal**
    - **danger**
    - **unknown**
  description
    string    **Definition**
    Chinese description.
    **Range**
    The value can contain 1 to 256 characters.
  description_en
    string    **Definition**
    English description.
    **Range**
    The value can contain 1 to 256 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "description": "Trojan horses Attack FTP and Satanz Backdoor",
  "description_en": "Trojan horses Attack FTP and Satanz Backdoor",
  "port": 666,
  "status": "normal",
  "type": "TCP"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
