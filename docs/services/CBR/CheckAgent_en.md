# CheckAgent

This API is used to check the Agent status required by application-consistent.

- Service: CBR (CBR)
- API Version: v1
- Request: `POST /v3/{{project_id}}/agent/check`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --agent_status.[N].resource_id
    required    string    body    ID of the resource to be checked
  --agent_status.[N].resource_type
    required    string    body    Type of the resource to be checked. Possible values are **OS::Nova::Server** (ECS) and **OS::Ironic::BareMetalServer** (BMS).
  --agent_status.[N].resource_name
    optional    string    body    Name of the resource to be checked
```

## Examples

```bash
hcloud CBR CheckAgent --cli-profile=profileName --project_id=value --agent_status.[N].resource_id=value --agent_status.[N].resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  agent_status.[N].code
    integer    Error code returned upon an Agent connection failure
  agent_status.[N].installed
    boolean    Whether the Agent is installed
  agent_status.[N].is_old
    boolean    Whether the installed Agent is of an earlier version
  agent_status.[N].message
    string    Error information that explains why the Agent cannot be connected
  agent_status.[N].resource_id
    string    Resource ID
  agent_status.[N].version
    string    Agent version ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agent_status": [
    {
      "code": null,
      "installed": false,
      "is_old": null,
      "message": null,
      "resource_id": "6c0e29fc-5eaa-4f76-af9e-cc79895f70d7",
      "version": null
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
