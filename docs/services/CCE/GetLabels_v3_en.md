# GetLabels

This API is used to obtain the labels of all nodes in a cluster.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/labels`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
```

## Examples

```bash
hcloud CCE GetLabels/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  kind
    string    **Definition** 
    API type 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    Labels
  apiVersion
    string    **Definition** 
    API version 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    v3
  spec.{*}.{*}.[N]
    array<string>    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v3",
  "kind": "Labels",
  "spec": {
    "DefaultPool": {
      "key2": [
        "value1",
        "value2"
      ]
    },
    "nodePoolId": {
      "key1": [
        "value1",
        "value2"
      ]
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
