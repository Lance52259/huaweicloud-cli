# EnableDataConsumption

This API is used to enable real-time consumption.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `POST /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/tables/{{table_id}}/consumption`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --table_id
    required    string    path    Table ID.
  --workspace_id
    required    string    path    Workspace ID.
```

## Examples

```bash
hcloud SecMaster EnableDataConsumption/v2 --cli-profile=profileName --project_id=value --table_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  table_name
    string    Table name.
  dataspace_id
    string    Data space ID.
  pipe_id
    string    Pipeline ID.
  pipe_name
    string    Pipeline name.
  status
    string    **Definition**
    Status.
    - **ENABLED**
    - **DISABLED**
    
    **Constraints**
    N/A
    **Range**
    - ENABLED
    - DISABLED
    
    **Default Value**
    N/A
  type
    string    **Definition**
    Network type.
    - **INTERNET**: Internet
    - **INTRANET** intranet
    
    **Constraints**
    N/A
    **Range**
    - INTERNET
    - INTRANET
    
    **Default Value**
    N/A
  access_point
    string    Domain name of the access point. Format: {dataspace}.{endpoint}.
  subscription
    string    Subscription name.
  table_id
    string    Table ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_point": "f97e7867-5bfb-4ee7-a669-b9c3804142b5",
  "status": "enable",
  "subscription": "Subscription-ba794912-23f5-4c5d-a51d-6f1349805a6f",
  "table_id": "51933e47-5111-4b6f-b2d7-75966781da2e",
  "table_name": "s_afdasdf",
  "type": "intranet"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
