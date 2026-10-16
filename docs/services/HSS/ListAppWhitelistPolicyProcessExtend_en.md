# ListAppWhitelistPolicyProcessExtend

This API is used to query the extended process list of the process whitelist policy.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/app/{{policy_id}}/process-extend`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    path    **Definition**
    Policy ID.
    **Constraints**
    Mandatory.
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --host_id
    required    string    query    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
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
hcloud HSS ListAppWhitelistPolicyProcessExtend --cli-profile=profileName --project_id=value --policy_id=value --host_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].process_name
    string    **Definition**
    Process name.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].process_path
    string    **Definition**
    Process path.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].process_hash
    string    Process hash
  data_list.[N].container_id
    string    **Definition**
    Container ID.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].cmdline
    string    **Definition**
    Process command line.
    **Range**
    N/A
  data_list.[N].file_size
    integer    **Definition**
    File size.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "cmdline": "/sbin/agetty --noclear tty1 linux",
      "container_id": "608xxxxx51cd6xxxxx8f97xxxxxe0fe",
      "file_size": 1024,
      "process_hash": "054c4a608a454b51cd68b9448f97d6b30e0fe7b94a0c13997bc644b682b80568",
      "process_name": "agetty",
      "process_path": "/usr/sbin/agetty"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
