# ListResourceFlavors

This API is used to obtain available resource specifications. This API is used when you need to view or select resource specifications to create resource pools, allocate resources, or learn available resource specifications. Before using this API, ensure that you have the required permissions (such as administrator permissions or resource management permissions). After the API is called, the system returns the resource specifications, including the specification ID, name, number of CPUs, memory size, and storage capacity. If you do not have the required permission or the resource specifications are not configured, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/resourceflavors`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --continue
    optional    string    query    **Definition**: Offset parameter of the pagination query
    **Constraints**: N/A
    **Range**: The value is obtained from the **metadata.continue** field in the response to the last pagination query. An empty value indicates no offset.
    **Default Value**: N/A
  --labelSelector
    optional    string    query    **Definition**: Tag filtering query
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --limit
    optional    integer    query    **Definition**: Number of resources returned in a single pagination query
    **Constraints**: N/A
    **Range**: 0 to 500
    **Default Value**: **500**
```

## Examples

```bash
hcloud ModelArts ListResourceFlavors --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    **Definition**: API version of a resource.
    **Range**:
    - **v1**: The current resource version is v1.
  kind
    string    **Definition**: Resource type.
    **Range**:
    - **ResourceFlavorList**: resource flavors
  metadata.continue
    string    **Definition**: Offset parameter of the pagination query.
    **Range**: The value is obtained from the **metadata.continue** field in the response to the last pagination query. An empty value indicates no offset.
  metadata.remainingItemCount
    integer    **Definition**: Number of remaining resources in a pagination query.
    **Default Value**: N/A
  items.[N].apiVersion
    string    **Definition**: API version of a resource.
    **Range**:
    - **v1**: The current resource version is v1.
  items.[N].kind
    string    **Definition**: Resource type.
    **Range**:
    - **ResourceFlavor**: resource flavor
  items.[N].metadata.name
    string    **Definition**: Resource flavor ID.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].metadata.labels.os.modelarts/scope
    string    **Definition**: Job types supported by the resource flavor. Use periods (.) to separate multiple job types.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].metadata.annotations.os.modelarts.flavor/image.filter
    string    **Definition**: Filter criteria of private images supported by the resource flavor.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].spec.type
    string    **Definition**: Resource flavor type.
    **Range**:
    - **Dedicate**: physical resource flavor Physical resource flavors can be used to create node resources.
    [- **Logical**: logical resource flavor] (tag:hcso)
  items.[N].spec.cpuArch
    string    **Definition**: Compute architecture of a resource flavor.
    **Range**:
    - **x86**: x86 architecture
    - **arm64**: Arm architecture
  items.[N].spec.cpu
    string    **Definition**: Number of CPU cores of a resource flavor.
    **Range**: N/A
  items.[N].spec.memory
    string    **Definition**: Memory size of a resource flavor, in GiB.
    **Range**: N/A
  items.[N].spec.gpu.type
    string    **Definition**: PU type.
    **Range**: N/A
  items.[N].spec.gpu.size
    string    **Definition**: Number of chips. The value is reserved for backwards compatibility.
    **Range**: N/A
  items.[N].spec.gpu.memory
    string    **Definition**: Single-PU memory size.
    **Range**: N/A
  items.[N].spec.gpu.card
    string    **Definition**: Number of PUs.
    **Range**: N/A
  items.[N].spec.gpu.chip
    string    **Definition**: Number of chips. The value is the same as that of the **size** field.
    **Range**: N/A
  items.[N].spec.npu.type
    string    **Definition**: PU type.
    **Range**: N/A
  items.[N].spec.npu.size
    string    **Definition**: Number of chips. The value is reserved for backwards compatibility.
    **Range**: N/A
  items.[N].spec.npu.memory
    string    **Definition**: Single-PU memory size.
    **Range**: N/A
  items.[N].spec.npu.card
    string    **Definition**: Number of PUs.
    **Range**: N/A
  items.[N].spec.npu.chip
    string    **Definition**: Number of chips. The value is the same as that of the **size** field.
    **Range**: N/A
  items.[N].spec.dataVolume.[N].volumeType
    string    **Definition**: Disk type.[ For details, see [Disk Types and Performance](https://support.huaweicloud.com/en-us/productdesc-evs/en-us_topic_0044524691.html).](tag:hc)
    **Range**:
    - **SSD**: ultra-high I/O disk
    - **GPSSD**: general-purpose SSD
    - **SAS**: high I/O disk
  items.[N].spec.dataVolume.[N].size
    string    **Definition**: Disk size, in GiB.
    **Range**: N/A
  items.[N].spec.billingModes.[N]
    array<integer>    **Definition**: Billing mode supported by a resource flavor.
  items.[N].spec.billingCode
    string    **Definition**: Billing code of a resource flavor.
    **Range**: N/A
  items.[N].spec.jobFlavors.[N]
    array<string>    **Definition**: List of job types supported by a resource flavor.
  items.[N].status.phase.{*}
    string    **Definition**: Capacity status of a resource flavor. The value is in the key-value pair format. The key is the AZ code, and the value is the resource status of the AZ. The options are as follows:
    - **normal**: normal
    - **soldout**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v1",
  "items": [
    {
      "apiVersion": "v1",
      "kind": "ResourceFlavor",
      "metadata": {
        "labels": {},
        "name": "modelarts.vm.cpu8u32g"
      },
      "spec": {
        "billingCode": "modelarts.vm.cpu.8ud",
        "billingModes": [
          0
        ],
        "cpu": "8",
        "cpuArch": "x86",
        "memory": "32Gi",
        "type": "Dedicate"
      },
      "status": {
        "phase": {
          "cn-north-7a": "soldout",
          "cn-north-7b": "soldout",
          "cn-north-7c": "normal"
        }
      }
    }
  ],
  "kind": "ResourceFlavorList",
  "metadata": {}
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "ModelArts.50001000",
  "error_msg": "token is invalid"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ModelArts.50005101",
  "error_msg": "Resourceflavor not found."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
