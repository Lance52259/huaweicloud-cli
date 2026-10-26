# CreateConfigSet

This API is used to create a configuration set.

- Service: UCS (UCS)
- API Version: v1
- Request: `POST /v1/configsets`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --name
    required    string    body    Configuration set name
  --namespace
    required    string    body    Namespace
  --bucketSpec
    optional    object    body    Basic information about an OBS bucket
  --clusterInfo.clusterID
    optional    string    body    Cluster ID
  --clusterInfo.clusterName
    optional    string    body    Cluster name
  --clusterInfo.clusterPath
    optional    string    body    Cluster path
  --configSetType
    optional    string    body    Configuration set type
  --gitRepositorySpec.interval
    optional    string    body    Interval for periodically checking repository updates. For example, **1m** indicates 1 minute.
  --gitRepositorySpec.ref.branch
    optional    string    body    Git branch to be checked out. If no other fields are defined, the **master** branch is checked out by default.
  --gitRepositorySpec.secretRef.name
    optional    string    body    Referent name
  --gitRepositorySpec.timeout
    optional    string    body    Timeout duration for Git operations (such as clone). The default value is 60 seconds.
  --gitRepositorySpec.url
    optional    string    body    Git repository address
  --helmChartSpec
    optional    object    body    Helm chart specification
  --helmRepositorySpec
    optional    object    body    Basic information about the Helm repository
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
  --repoName
    optional    string    body    Source code repository name
  --secretInfo.authMode
    optional    string    body    Authentication mode
  --secretInfo.secret
    optional    object    body    Secret that stores the authentication credential
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud UCS CreateConfigSet --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS CreateConfigSet --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bucketSpec": "value",
    "clusterInfo": {
      "clusterID": "value",
      "clusterName": "value",
      "clusterPath": "value"
    },
    "configSetType": "value",
    "gitRepositorySpec": {
      "interval": "value",
      "ref": {
        "branch": "value"
      },
      "secretRef": {
        "name": "value"
      },
      "timeout": "value",
      "url": "value"
    },
    "helmChartSpec": "value",
    "helmRepositorySpec": "value",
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
    "namespace": "value",
    "repoName": "value",
    "secretInfo": {
      "authMode": "value",
      "secret": "value"
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud UCS CreateConfigSet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  uid
    string    Configuration set ID
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "uid": "7e1b45ef-84ab-4604-9a49-c9cba87cb1cd"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
