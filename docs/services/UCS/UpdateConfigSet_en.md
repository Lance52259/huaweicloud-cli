# UpdateConfigSet

This API is used to update a configuration set, excluding the repository source.

- Service: UCS (UCS)
- API Version: v1
- Request: `PUT /v1/configsets/{{configsetid}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud UCS UpdateConfigSet --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS UpdateConfigSet --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "helmReleaseSpec": {},
    "kustomizationSpec": {
      "interval": "string",
      "path": "string",
      "prune": true,
      "sourceRef": {
        "kind": "string",
        "name": "string"
      },
      "targetNamespace": "string",
      "timeout": "string"
    },
    "name": "string",
    "namespace": "string"
  },
  "path": {
    "configsetid": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud UCS UpdateConfigSet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
