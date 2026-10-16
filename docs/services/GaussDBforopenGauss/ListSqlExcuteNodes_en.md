# ListSqlExcuteNodes

This API is used to query nodes where there are slow SQL statements based on the instance ID.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/slow-sql-execute-node`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --action
    required    string    body    **Definition**:
    Type.
    **Constraints**:
    The value can only be slow.
    **Range**:
    - slow
    
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud GaussDBforopenGauss ListSqlExcuteNodes --cli-profile=profileName --project_id=value --instance_id=value --action=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  nodes.[N].node_id
    string    **Definition**:
    Node ID.
    **Range**:
    N/A
  nodes.[N].node_name
    string    **Definition**:
    Node name.
    **Range**:
    N/A
  nodes.[N].role
    string    **Definition**:
    Node role.
    **Range**:
    - master：primary node.
    - slave：standby node.
    - secondary：log node.
    - readreplica：read replica.
  nodes.[N].instance_id
    string    **Definition**:
    Instance ID.
    **Range**:
    N/A
  nodes.[N].component_type
    string    **Definition**:
    Component type.
    **Range**:
    - CN：CN component.
    - DN：DN component.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "nodes": [
    {
      "component_type": "CN",
      "instance_id": "d04686c6baae4f65a742771186f47b7ain14",
      "node_id": "0d9ca6ce53ef4c158aab7084e9885108no14",
      "node_name": "gauss-xhy_gaussdbv5_hcs2-0_0",
      "role": "master"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
