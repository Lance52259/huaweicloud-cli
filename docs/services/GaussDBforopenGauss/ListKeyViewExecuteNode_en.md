# ListKeyViewExecuteNode

This API is used to obtain information about the nodes where key views can be delivered.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/key-view-execute-node`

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
  --
    optional    object    body    -
```

## Examples

1. Run `hcloud GaussDBforopenGauss ListKeyViewExecuteNode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListKeyViewExecuteNode --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ListKeyViewExecuteNode --cli-profile=profileName --cli-jsonInput=request.json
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
  nodes.[N].type
    string    **Definition**:
    Component type.
    **Range**:
    - CN：CN component.
    - DN：DN component.
  nodes.[N].distributed_id
    string    **Definition**:
    Distributed ID.
    **Range**:
    N/A
  nodes.[N].component_id
    string    **Definition**:
    Component ID.
    **Range**:
    N/A
  nodes.[N].detail
    string    **Definition**:
    Description.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "nodes": [
    {
      "component_id": "dn_6001",
      "detail": "Normal",
      "distributed_id": "60011",
      "node_id": "faed3373b25a46c99c5897681ffcb285no14",
      "node_name": "gauss-cdd_root_0",
      "role": "master",
      "type": "DN"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
