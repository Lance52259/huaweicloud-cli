# ListInstallation

This API is used to query the installation script list.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/nodes/installation-scripts`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
```

## Examples

```bash
hcloud SecMaster ListInstallation/v1 --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Count.
  records.[N].commands
    string    Method.
  records.[N].os_type
    string    OS type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "records": [
    {
      "commands": "curl -k -o /opt/cloud/isap-agent.tar.gz --create-dirs https://secxxer.xxx.xxx.com/v1/09xxxx0527/workspaces/ffxxxc28b/collector/files/isap-agent.tar.gz \u0026\u0026 tar -xzvf /oxxx/isap-agent.tar.gz -C /oxxx \u0026\u0026 sh /oxxx/isxxxnt.sh 09xxxx527 ff867xxxxc28b https://sxxter.xxx.xxx.com https://ixx.xxx.xxx.com/v3/auth/tokens",
      "os_type": "Euler"
    },
    {
      "commands": "curl -k -o /opt/cloud/isap-agent.tar.gz --create-dirs https://secxxxter.xxx.xxx.com/v1/09xxx527/workspaces/ff8xxx8b/collector/files/isxxxnt.tar.gz \u0026\u0026 tar -xzvf /oxxx/isaxxxent.tar.gz -C /oxxx \u0026\u0026 sh /oxxx/isxnt.sh 099xxxx27 ff86xxxx8b https://sexxxter.xxx.xxx.com https://ixm.xxx.xxx.com/v3/auth/tokens",
      "os_type": "CentOS"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
