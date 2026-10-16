# ListIsapComponents

This API is used to query the component list.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/components`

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
hcloud SecMaster ListIsapComponents/v1 --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Number of components.
  records.[N].component_id
    string    Component ID.
  records.[N].component_name
    string    Component name.
  records.[N].create_time
    integer    Millisecond timestamp.
  records.[N].description
    string    Description.
  records.[N].history_version
    string    Historical versions.
  records.[N].maintainer
    string    Retain.
  records.[N].time_zone
    string    Time zone.
  records.[N].update_time
    integer    Millisecond timestamp.
  records.[N].upgrade
    string    **Definition**
    Upgrade.
    - **NEED_UPGRADE**: It needs to be upgraded.
    - **UPGRADING**: It is being upgraded.
    - **SUCCESS_UPGRADE**: It is upgraded successfully.
    - **FAIL_UPGRADE**: It fails to be upgraded.
    
    **Constraints**
    N/A
    **Range**
    - NEED_UPGRADE
    - UPGRADING
    - SUCCESS_UPGRADE
    - FAIL_UPGRADE
    
    **Default Value**
    N/A
  records.[N].upgrade_fail_message
    string    Update failure message.
  records.[N].version
    string    SecMaster edition.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "records": [
    {
      "component_id": "160363xxx1444",
      "component_name": "logstash",
      "create_time": 1671171503419,
      "description": "Logstash is an engine.",
      "history_version": "",
      "maintainer": "sys",
      "time_zone": "",
      "update_time": 1671171503419,
      "upgrade": "NEED_UPGRADE",
      "upgrade_fail_message": "",
      "version": "1.0.0"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
