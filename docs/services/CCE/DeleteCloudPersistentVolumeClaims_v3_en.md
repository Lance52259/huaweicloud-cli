# DeleteCloudPersistentVolumeClaims

This API is used to delete a PVC from a specified namespace. Using this API, you can determine whether to retain the cloud storage volume associated with the PVC. This API has been deprecated. Use the corresponding Kubernetes PV API instead.
> The URL for storage management is in the format of **https://{clusterid}.Endpoint/uri**. In the URL, *{clusterid}* indicates the cluster ID, and *uri* indicates the resource path, that is, the path for API access. If *https://Endpoint/uri* is used, the **X-Cluster-ID** parameter in the request header must be specified.

- Service: CCE (CCE)
- API Version: v3
- Request: `DELETE /api/v1/namespaces/{{namespace}}/cloudpersistentvolumeclaims/{{name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Cluster-ID
    optional    string    header    Cluster ID. This field is mandatory when the URL format **https://Endpoint/uri** is used. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --name
    required    string    path    Name of the PVC to be deleted.
  --namespace
    required    string    path    Namespace where the PVC is located.
  --deleteVolume
    optional    string    query    Whether to delete associated backend cloud storage volume after the PVC is deleted. The value can be **true** (delete) or **false** (not delete). The value defaults to **false**.
  --storageType
    optional    string    query    Cloud storage type. This parameter is used together with deleteVolume. That is, **deleteVolume** and **storageType** must be configured at the same time.
    - **bs**: EVS
    - **nfs**: SFS1.0
    - **obs**: OBS
    - **efs**: SFS Turbo
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE DeleteCloudPersistentVolumeClaims/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE DeleteCloudPersistentVolumeClaims/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "name": "value",
    "namespace": "value"
  },
  "query": {
    "deleteVolume": "value",
    "storageType": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCE DeleteCloudPersistentVolumeClaims/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    API version. The value is fixed at **v1**.
  kind
    string    API type. The value is fixed at **PersistentVolumeClaim**.
  metadata.name
    string    PVC name. Enter 1 to 253 characters starting and ending with a letter or digit. Only lowercase letters, digits, hyphens (-), and periods (.) are allowed. PVC names must be unique in a namespace.
  metadata.labels.{*}
    string    PVC labels, in the format of key-value pairs.
    
    
    - **Key**: Enter 1 to 63 characters, starting with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed. A DNS subdomain can be prefixed to a key and contain a maximum of 253 characters. Example DNS subdomain: example.com/my-key
    
    - **Value**: The value can be left blank or contain 1 to 63 characters that start with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed in the character string.
  spec.volumeID
    string    ID of an existing storage volume.
    - If an SFS, EVS, or SFS Turbo volume is used, set this parameter to the ID of the volume.
    - If an OBS bucket is used, set this parameter to the OBS bucket name.
  spec.storageType
    string    Cloud storage class. This parameter is used together with **volumeID**. That is, **volumeID** and **storageType** must be configured at the same time.
    
    - **bs**: EVS
    - **nfs**: SFS 1.0
    - **obs**: OBS
    - **efs**: SFS Turbo
  spec.accessModes.[N]
    array<string>    Access mode of the volume. Only the first value in all selected options is valid.
    - **ReadWriteOnce**: The volume can be mounted as read-write by a single node.
      >This function is supported only when the cluster version is v1.13.10 and the storage-driver version is 1.0.19.
    - **ReadOnlyMany** (default): The volume can be mounted as read-only by many nodes.
    - **ReadWriteMany**: The volume can be mounted as read-write by many nodes.
  spec.storageClassName
    string    Storage class name of the PVC.
  spec.volumeName
    string    Name of the PV bound to the PVC.
  spec.resources.limits.{*}
    string    Resource limits. This parameter is invalid during creation.
  spec.resources.requests.{*}
    string    Resource requests. This parameter is invalid during creation.
  spec.volumeMode
    string    PV type specified by the PVC.
  status.accessModes.[N]
    array<string>    Access mode of the PV.
  status.capacity
    string    Actual resources and capacity of the PV.
  status.phase
    string    Current status of the PVC.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
