# UpdateConfigSet

This API is used to update a configuration set, excluding the repository source.

- Service: UCS (UCS)
- API Version: v1
- Request: `PUT /v1/configsets/{{configsetid}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --configsetid
    required    string    path    Configuration set ID
  --helmReleaseSpec
    optional    object    body    Helm chart–based deployment configuration (Currently, **HelmRelease** is not supported.)
  --kustomizationSpec.interval
    optional    string    body    Interval at which the controller executes kustomization synchronization and verification
  --kustomizationSpec.path
    optional    string    body    Path of the **kustomization.yaml** file
  --kustomizationSpec.prune
    optional    boolean    body    Whether to enable garbage collection
  --kustomizationSpec.sourceRef.kind
    optional    string    body    Type of the referent. The value must be **OCIRepository**, **GitRepository**, or **Bucket**.
  --kustomizationSpec.sourceRef.name
    optional    string    body    Referent name
  --kustomizationSpec.targetNamespace
    optional    string    body    Namespace to be set or overridden in the **kustomization.yaml** file
  --kustomizationSpec.timeout
    optional    string    body    Timeout for the verification, application, and health check operations
  --name
    optional    string    body    Configuration set name
  --namespace
    optional    string    body    Namespace
```

## Examples

1. Run `hcloud UCS UpdateConfigSet --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS UpdateConfigSet --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "helmReleaseSpec": "value",
    "kustomizationSpec": {
      "interval": "value",
      "path": "value",
      "prune": true,
      "sourceRef": {
        "kind": "value",
        "name": "value"
      },
      "targetNamespace": "value",
      "timeout": "value"
    },
    "name": "value",
    "namespace": "value"
  },
  "path": {
    "configsetid": "value"
  }
}
```

```bash
hcloud UCS UpdateConfigSet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
