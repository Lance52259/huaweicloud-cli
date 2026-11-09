# CreatePoolPlugin

This API is used to create plugin instances.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/pools/{{pool_name}}/plugins`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_name
    required    string    path    Resource pool name.
  --apiVersion
    required    string    body    **Definition**: API resource type. The value is fixed at **Plugin** and cannot be changed.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --kind
    required    string    body    API version. The value is fixed at **v2** and cannot be changed.
  --spec.template.name
    required    string    body    Name of the plugin template to be installed, for example, **log-agent**.
  --spec.template.inputs.{*}
    optional    object    body    Plugin template installation parameters (varying depending on the plugin). During the plugin upgrade, you need to specify all the installation parameters. If the parameters are not specified, the default values in the plugin template are used. The current plugin installation parameters can be obtained through the API for querying plugin instances.
  --spec.template.version
    optional    string    body    Version of the plugin to be installed or upgraded.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts CreatePoolPlugin --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CreatePoolPlugin --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apiVersion": "v2",
    "kind": "Plugin",
    "spec": {
      "template": {
        "inputs": {
          "{*}": "value"
        },
        "name": "node-local-dns",
        "version": "1.6.36"
      }
    }
  },
  "path": {
    "pool_name": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts CreatePoolPlugin --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    **Definition**: API version.
    **Range**:
    - **v2**
  kind
    string    Type of the plugin instance. Options:
    - **Plugin**: plugin
  metadata.name
    string    Name of the plugin instance.
  metadata.creationTimestamp
    string    Creation time.
  spec.template.name
    string    Name of the plugin template to be installed, for example, **log-agent**.
  spec.template.version
    string    Version of the plugin to be installed or upgraded.
  spec.template.inputs.{*}
    object    Plugin template installation parameters (varying depending on the plugin). During the plugin upgrade, you need to specify all the installation parameters. If the parameters are not specified, the default values in the plugin template are used. The current plugin installation parameters can be obtained through the API for querying plugin instances.
  status.phase
    string    Plugin instance status. Options:
    - **Pending**: The plugin is being installed.
    - **Running**: All of the plugin instances are running. This specifies that the plugin runs properly.
    - **Updating**: The plugin is being updated.
    - **Abnormal**: The plugin instances are abnormal and the plugin cannot be used. You can click the status to view the failure cause.
    - **Deleting**: The plugin is being deleted.
  status.version
    string    Version of the plugin instances.
  status.reason
    string    Details about the plugin instance installation failure.
  status.values
    string    Installation parameters of the plugin instances. The parameters vary depending on the plugin.
  status.resources.[N].involvedObject.kind
    string    API type of the resource object, for example, **DaemonSet** and **Deployment**.
  status.resources.[N].involvedObject.apiVersion
    string    **Definition**: API version of the resource object.
    **Range**: N/A
  status.resources.[N].involvedObject.namespace
    string    Namespace of the resource object.
  status.resources.[N].involvedObject.name
    string    Name of the resource object.
  status.resources.[N].involvedObject.uid
    string    Unique ID of the resource object.
  status.resources.[N].involvedObject.resourceVersion
    string    Current version of the resource object.
  status.resources.[N].replicas
    integer    Number of replicas of the resource object.
  status.resources.[N].limits.{*}
    string    Limit on requested resources.
  status.resources.[N].requests.{*}
    string    Requested resources.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v2",
  "kind": "Plugin",
  "spec": {
    "template": {
      "inputs": {
        "custom": {
          "enable_dnsconfig_admission": true,
          "nameserver": "135.0.0.1",
          "ndots": "8",
          "search": "1321"
        },
        "flavor": {
          "description": "High available",
          "name": "HA",
          "resources": [
            {
              "limitsCpu": "250m",
              "limitsMem": "512Mi",
              "name": "node-local-dns-admission-controller",
              "replicas": 2,
              "requestsCpu": "250m",
              "requestsMem": "512Mi"
            },
            {
              "limitsCpu": "500m",
              "limitsMem": "512Mi",
              "name": "node-local-dns-cache",
              "requestsCpu": "25m",
              "requestsMem": "5Mi"
            }
          ],
          "size": "large"
        }
      },
      "name": "node-local-dns",
      "version": "1.6.36"
    }
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "ModelArts.50004000",
  "error_msg": "Bad request."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
