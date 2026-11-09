# CreateCloudPersistentVolumeClaims

This API is used to create a PersistentVolumeClaim (PVC) in a specified namespace. A PVC is a request for PersistentVolume (PV). The PV carries details of real cloud storage such as EVS disks, SFS file systems, and OBS buckets. This API is to be deprecated. Use the corresponding Kubernetes PVC API instead.


> The URL for storage management is in the format of **https://{clusterid}.Endpoint/uri**. In the URL, *{clusterid}* indicates the cluster ID, and *uri* indicates the resource path, that is, the path for API access. If *https://Endpoint/uri* is used, the **X-Cluster-ID** parameter in the request header must be specified.

- Service: CCE (CCE)
- API Version: v3
- Request: `POST /api/v1/namespaces/{{namespace}}/cloudpersistentvolumeclaims`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Cluster-ID
    optional    string    header    Cluster ID. This field is mandatory when the URL format **https://Endpoint/uri** is used. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --namespace
    required    string    path    Namespace where the PVC is located.
    
    Constraints:
    
    - Custom namespace. You must create a namespace in the cluster before using it.
    
    - The namespace provided by the system is namespace **default**.
    
    - Namespaces **kube-system** and **kube-public** cannot be used.
  --apiVersion
    required    string    body    API version. The value is fixed at **v1**.
  --kind
    required    string    body    API type. The value is fixed at **PersistentVolumeClaim**.
  --metadata.name
    required    string    body    PVC name. Enter 1 to 253 characters starting and ending with a letter or digit. Only lowercase letters, digits, hyphens (-), and periods (.) are allowed. PVC names must be unique in a namespace.
  --spec.accessModes.[N]
    required    array<string>    body    Access mode of the volume. Only the first value in all selected options is valid.
    - **ReadWriteOnce**: The volume can be mounted as read-write by a single node.
      >This function is supported only when the cluster version is v1.13.10 and the storage-driver version is 1.0.19.
    - **ReadOnlyMany** (default): The volume can be mounted as read-only by many nodes.
    - **ReadWriteMany**: The volume can be mounted as read-write by many nodes.
  --spec.storageType
    required    string    body    Cloud storage class. This parameter is used together with **volumeID**. That is, **volumeID** and **storageType** must be configured at the same time.
    
    - **bs**: EVS
    - **nfs**: SFS 1.0
    - **obs**: OBS
    - **efs**: SFS Turbo
  --spec.volumeID
    required    string    body    ID of an existing storage volume.
    - If an SFS, EVS, or SFS Turbo volume is used, set this parameter to the ID of the volume.
    - If an OBS bucket is used, set this parameter to the OBS bucket name.
  --metadata.labels.{*}
    optional    string    body    PVC labels, in the format of key-value pairs.
    
    
    - **Key**: Enter 1 to 63 characters, starting with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed. A DNS subdomain can be prefixed to a key and contain a maximum of 253 characters. Example DNS subdomain: example.com/my-key
    
    - **Value**: The value can be left blank or contain 1 to 63 characters that start with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed in the character string.
  --spec.resources.limits.{*}
    optional    string    body    Resource limits. This parameter is invalid during creation.
  --spec.resources.requests.{*}
    optional    string    body    Resource requests. This parameter is invalid during creation.
  --spec.storageClassName
    optional    string    body    Storage class name of the PVC.
  --spec.volumeMode
    optional    string    body    PV type specified by the PVC.
  --spec.volumeName
    optional    string    body    Name of the PV bound to the PVC.
  --status.accessModes.[N]
    optional    array<string>    body    Access mode of the PV.
  --status.capacity
    optional    string    body    Actual resources and capacity of the PV.
  --status.phase
    optional    string    body    Current status of the PVC.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE CreateCloudPersistentVolumeClaims/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE CreateCloudPersistentVolumeClaims/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apiVersion": "string",
    "kind": "string",
    "metadata": {
      "labels": {
        "{*}": "value"
      },
      "name": "Example: my-pvc"
    },
    "spec": {
      "accessModes": [
        {}
      ],
      "resources": {
        "limits": {
          "{*}": "value"
        },
        "requests": {
          "{*}": "value"
        }
      },
      "storageClassName": "string",
      "storageType": "string",
      "volumeID": "string",
      "volumeMode": "string",
      "volumeName": "string"
    },
    "status": {
      "accessModes": [
        {}
      ],
      "capacity": "string",
      "phase": "string"
    }
  },
  "path": {
    "namespace": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCE CreateCloudPersistentVolumeClaims/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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

### Successful response example (HTTP 201)

```json
{
  "apiVersion": "v1",
  "kind": "PersistentVolumeClaim",
  "metadata": {
    "creationTimestamp": "2017-04-18T02:05:42Z",
    "name": " csms-dev-create ",
    "namespace": "default",
    "resourceVersion": "1793115",
    "selfLink": "/api/v1/namespaces/default/persistentvolumeclaims/db-mysql-0",
    "uid": "86b29e16-23db-11e7-9c83-fa163ec08232"
  },
  "spec": {
    "accessModes": [
      "ReadWriteMany"
    ],
    "resources": {
      "requests": {
        "storage": "1Gi"
      }
    },
    "volumeName": "csms-dev-create "
  },
  "status": {
    "accessModes": [
      "ReadWriteMany"
    ],
    "phase": "Pending"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
