# ShowNodeConfigTemplate

This API is used to obtain details about a node configuration template. This API is used when you need to view a node configuration template, manage node configurations, or perform related operations. Before using this API, ensure that the node configuration template exists and you have the required permission. After this API is called, the system returns the details of the specified node configuration template, including the template name, version, configuration parameters, and description. If the node configuration template does not exist or you do not have the access permission, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/nodeconfigtemplates/{{nodeconfigtemplate_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --nodeconfigtemplate_name
    required    string    path    **Definition**: Name of the node configuration template.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts ShowNodeConfigTemplate --cli-profile=profileName --project_id=value --nodeconfigtemplate_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    **Definition**: API version.
    **Range**: The value is fixed to **v2**.
  kind
    string    **Definition**: Configuration type.
    **Range**: The value is fixed to **NodeConfigTemplate**.
  metadata.name
    string    **Definition**: Node name.
    **Range**: The value is fixed to **node-config-template**.
  spec.dockerBaseSize
    integer    **Definition**: Available disk space of a single container on a resource pool node, in GB.
    **Range**: N/A
  spec.dockerLvmConfig.dockerThinPool
    integer    **Definition**: Percentage of Docker disks to data disks on nodes in a resource pool. For example, if the Docker disks take 20/ %of the data disks, the value of this parameter is **20**.
    **Range**: N/A
  spec.dockerLvmConfig.kubernetesLV
    integer    **Definition**: Percentage of Kubernetes disks to data disks on nodes in a resource pool. For example, if the Docker disks take 20/ %of the data disks, the value of this parameter is **20**.
    **Range**: N/A
  spec.dockerLvmConfig.dockerDiskType
    string    **Definition**: Disk type.
    **Range**:
    - **evs**: EVS disks
    - **ssd**: local SSDs
  spec.dockerLvmConfig.lvType
    string    **Definition**: LVM write mode.
    **Range**:
    - **striped**: striped mode in which multiple disks are used to form a strip to improve disk performance
    - **linear**: linear mode
  spec.osList.[N].name
    string    **Definition**: OS name.
    **Range**: N/A
  spec.osList.[N].imageId
    string    **Definition**: OS image ID. This field cannot be left blank for BMS specifications.
    **Range**: N/A
  spec.osList.[N].preferred
    boolean    **Definition**: Specifies whether it is preferred.
    **Range**: N/A
  spec.osList.[N].eos
    boolean    **Definition**: Specifies whether the OS is about to reach the end of service (EOS).
    **Range**: N/A
  spec.osList.[N].offline
    boolean    **Definition*: Specifies whether the OS is brought offline.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v1",
  "kind": "NodeConfigTemplate",
  "metadata": {
    "name": "base.template"
  },
  "spec": {
    "dockerBaseSize": 50,
    "dockerLvmConfig": {
      "dockerDiskType": "evs",
      "dockerThinPool": 90,
      "kubernetesLV": 10
    }
  }
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ModelArts.50005101",
  "error_msg": "Nodeconfigtemplate {name} not found"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
