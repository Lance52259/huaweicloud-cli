# ListPoolPlugins

This API is used to list plugin instances.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/pools/{{pool_name}}/plugins`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_name
    required    string    path    Resource pool name.
```

## Examples

```bash
hcloud ModelArts ListPoolPlugins --cli-profile=profileName --project_id=value --pool_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    **Definition**: API version.
    **Range**:
    - **v2**
  kind
    string    Resource type. Options:
    - **PluginList**: plugin list
  items.[N].apiVersion
    string    **Definition**: API version.
    **Range**:
    - **v2**
  items.[N].kind
    string    Type of the plugin instance. Options:
    - **Plugin**: plugin
  items.[N].metadata.name
    string    Name of the plugin instance.
  items.[N].metadata.creationTimestamp
    string    Creation time.
  items.[N].spec.template.name
    string    Name of the plugin template to be installed, for example, **log-agent**.
  items.[N].spec.template.version
    string    Version of the plugin to be installed or upgraded.
  items.[N].spec.template.inputs.{*}
    object    Plugin template installation parameters (varying depending on the plugin). During the plugin upgrade, you need to specify all the installation parameters. If the parameters are not specified, the default values in the plugin template are used. The current plugin installation parameters can be obtained through the API for querying plugin instances.
  items.[N].status.phase
    string    Plugin instance status. Options:
    - **Pending**: The plugin is being installed.
    - **Running**: All of the plugin instances are running. This specifies that the plugin runs properly.
    - **Updating**: The plugin is being updated.
    - **Abnormal**: The plugin instances are abnormal and the plugin cannot be used. You can click the status to view the failure cause.
    - **Deleting**: The plugin is being deleted.
  items.[N].status.version
    string    Version of the plugin instances.
  items.[N].status.reason
    string    Details about the plugin instance installation failure.
  items.[N].status.values
    string    Installation parameters of the plugin instances. The parameters vary depending on the plugin.
  items.[N].status.resources.[N].involvedObject.kind
    string    API type of the resource object, for example, **DaemonSet** and **Deployment**.
  items.[N].status.resources.[N].involvedObject.apiVersion
    string    **Definition**: API version of the resource object.
    **Range**: N/A
  items.[N].status.resources.[N].involvedObject.namespace
    string    Namespace of the resource object.
  items.[N].status.resources.[N].involvedObject.name
    string    Name of the resource object.
  items.[N].status.resources.[N].involvedObject.uid
    string    Unique ID of the resource object.
  items.[N].status.resources.[N].involvedObject.resourceVersion
    string    Current version of the resource object.
  items.[N].status.resources.[N].replicas
    integer    Number of replicas of the resource object.
  items.[N].status.resources.[N].limits.{*}
    string    Limit on requested resources.
  items.[N].status.resources.[N].requests.{*}
    string    Requested resources.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v2",
  "items": [
    {
      "apiVersion": "v2",
      "kind": "Plugin",
      "metadata": {
        "creationtimestamp": "2025-01-22T03:01:53Z",
        "name": "lite-cluster-ac7339d4-4858-11ec-9d-0200b0b-gpu-beta"
      },
      "spec": {
        "template": {
          "name": "gpu-beta"
        }
      },
      "status": {
        "phase": "Running",
        "reason": "Upgrade complete",
        "version": "1.2.15"
      }
    },
    {
      "apiVersion": "v2",
      "kind": "Plugin",
      "metadata": {
        "creationtimestamp": "2025-01-22T03:01:53Z",
        "name": "lite-cluster-ac7339d4-4858-11ec-a79d-0255ac100b0b-os-node-agent"
      },
      "spec": {
        "template": {
          "inputs": {
            "configs": {
              "metric_config": {
                "backNodeUp": true,
                "enable": true,
                "exporter": {
                  "enable": false,
                  "port": "10120"
                },
                "namespaces": [
                  "monitoring"
                ],
                "prometheus": {
                  "accessCode": "",
                  "prometheusId": ""
                },
                "uplink": "both"
              }
            }
          },
          "name": "os-node-agent",
          "version": "6.8.0-20250219120620"
        }
      },
      "status": {
        "phase": "Running",
        "reason": "Upgrade complete",
        "version": "6.8.0-20250219120620"
      }
    }
  ],
  "kind": "PluginList"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
