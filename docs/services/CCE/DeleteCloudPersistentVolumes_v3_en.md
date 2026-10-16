# DeleteCloudPersistentVolumes

This API is used to delete a PersistentVolume (PV) from a specified namespace. Using this API, you can determine whether to retain the cloud storage associated with the PV.


> The URL for storage management is in the format of **https://{clusterid}.Endpoint/uri**. In the URL, *{clusterid}* indicates the cluster ID, and *uri* indicates the resource path, that is, the path for API access. If *https://Endpoint/uri* is used, the **X-Cluster-ID** parameter in the request header must be specified.

- Service: CCE (CCE)
- API Version: v3
- Request: `DELETE /api/v1/cloudpersistentvolumes/{{name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Cluster-ID
    optional    string    header    Cluster ID. This field is mandatory when the URL format **https://Endpoint/uri** is used. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --name
    required    string    path    Name of the PersistentVolume to be deleted.
    
    Name format: **Volume name**[?deleteVolume=BOOLEAN&storageType=*Cloud storage volume type*]. The content in square brackets can be omitted. Example:
    
    volume-49f1?deleteVolume=true&storageType=bs
    
    volume-49f1
    
    In this architecture:
    
    - **deleteVolume**: Whether to delete the associated backend cloud storage volume after the PVC is deleted. The value can be **true** (delete) or **false** (not delete). Defaults to **false**. 
    
    > If the storage volume type is **efs**, this field must be set to **false**.
    
    - **storageType**: Cloud storage volume type. This field is used together with **deleteVolume**. That is, **deleteVolume** and **storageType** must be configured at the same time.
    
    >   - **bs**: EVS
    >   - **nfs**: SFS1.0
    >   - **obs**: OBS
    >   - **efs**: SFS Turbo
```

## Examples

```bash
hcloud CCE DeleteCloudPersistentVolumes/v3 --cli-profile=profileName --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    API version. The value is fixed at **v1**.
  kind
    string    API type. The value is fixed at **PersistentVolume**.
  metadata.name
    string    PV name. Enter 1 to 253 characters starting and ending with a letter or digit. Only lowercase letters, digits, hyphens (-), and periods (.) are allowed. PV names must be unique in a namespace.
  metadata.labels.{*}
    string    PV labels, in the format of key-value pairs.
    
    
    - **Key**: Enter 1 to 63 characters, starting with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed. A DNS subdomain can be prefixed to a key and contain a maximum of 253 characters. Example DNS subdomain: example.com/my-key
    
    - **Value**: The value can be left blank or contain 1 to 63 characters that start with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed in the character string.
    
    
    Example: "foo": "bar"
  spec.flexVolume.driver
    string    Name of the FlexVolume storage plug-in. Set this parameter based on the storage volume type.
    
    - huawei.com/fuxivol (EVS)
    - huawei.com/fuxinfs (SFS)
    - huawei.com/fuxiobs (OBS)
    - huawei.com/fuxiefs (SFS Turbo)
  spec.flexVolume.fsType
    string    File system type. Set this parameter based on the storage volume type.
    
    - **ext4**: EVS
    - **nfs**: SFS
    - **obs**: OBS
    - **efs**: SFS Turbo
  spec.flexVolume.options.fsType
    string    File system type. Set this parameter based on the storage volume type.
    
    - ext4 (EVS)
    - nfs (SFS)
    - obs (OBS)
    - efs (SFS Turbo)
  spec.flexVolume.options.region
    string    Region where the cloud storage is located.
  spec.flexVolume.options.volumeID
    string    Universally unique identifier (UUID) of the cloud storage. If the cloud storage is an OBS bucket, set this parameter to the bucket name.
  spec.flexVolume.options.storageType
    string    Cloud storage volume type.
    - bs (EVS)
    - nfs (SFS)
    - obs (OBS)
    - efs (SFS Turbo)
  spec.persistentVolumeReclaimPolicy
    string    PV reclaim policy. Possible values:
    - **Retain**: allows manual reclamation of the resource. When the PVC is deleted, the PV still exists and the volume is considered "released".
    
    **Recycle**: performs a basic scrub (rm -rf / thevolume / *) on the volume and makes it available again for a new claim.
    
    - **Delete**: deletes the PV from Kubernetes, as well as the associated storage asset in the external infrastructure. This is the default for dynamically provisioned volumes as they inherit their StorageClass.
  spec.accessModes.[N]
    array<string>    Access mode of the volume.
    
    - **ReadWriteOnce**: The volume can be mounted as read-write by a single node.
    
      > This function is supported only when the cluster version is v1.13.10 and the storage-driver version is 1.0.19.
    
    - **ReadOnlyMany**: The volume can be mounted as read-only by many nodes.
    - **ReadWriteMany**: The volume can be mounted as read-write by many nodes.
  status.accessModes.[N]
    array<string>    Access mode of the PV.
  status.phase
    string    PV status. Possible values:
    
    - **Available: not bound to any PVC.
    - **Bound**: already bound to a PVC.
    - **Released**: The PVC bound to the PV has been deleted, but the PV has not been made available again for a new claim in the cluster.
    - **Failed**: Automatic reclaim of the volume has failed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v1",
  "kind": "PersistentVolume",
  "metadata": {
    "creationTimestamp": "2017-05-11T08:58:51Z",
    "labels": {
      "app": "test"
    },
    "name": "pv-test",
    "resourceVersion": "180886",
    "selfLink": "/api/v1/persistentvolumes/pv-test",
    "uid": "0d93181d-3628-11e7-9093-fa163e8c373b"
  },
  "spec": {
    "accessModes": [
      "ReadWriteMany"
    ],
    "capacity": {
      "storage": "1Gi"
    },
    "flexVolume": {
      "driver": "huawei.com/fuxivol",
      "fsType": "ext4",
      "options": {
        "fsType": "ext4",
        "kubernetes.io/namespace": "default",
        "volumeID": "0781b22f-4d89-4e9c-b026-80e545cea16c"
      }
    },
    "persistentVolumeReclaimPolicy": "Delete"
  },
  "status": {
    "phase": "Available"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
