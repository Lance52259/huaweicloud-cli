# ShowGitOpsStatus

This API is used to obtain the progress of enabling GitOps.

- Service: UCS (UCS)
- API Version: v1
- Request: `GET /v1/clusters/{{clusterid}}/gitops`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --clusterid
    required    string    path    Cluster ID
```

## Examples

```bash
hcloud UCS ShowGitOpsStatus --cli-profile=profileName --clusterid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  metadata.resourceVersion
    string    Server's internal version
  metadata.continue
    string    Whether there is data on the next page that needs to be returned
  metadata.remainingItemCount
    string    The number of items in the list that are not included in this response
  items.[N].metadata.uid
    string    Resource ID
  items.[N].metadata.name
    string    Resource name
  items.[N].metadata.generateName
    string    If no name is provided, the server uses the prefix to generate a unique name.
  items.[N].metadata.namespace
    string    Namespace
  items.[N].metadata.labels.{*}
    string    Label
  items.[N].metadata.annotations.{*}
    string    Annotation
  items.[N].metadata.creationTimestamp
    string    Creation time
  items.[N].metadata.updateTimestamp
    string    Update time
  items.[N].metadata.resourceVersion
    string    Internal version of a resource
  items.[N].metadata.generation
    string    Generation of the desired resource state
  items.[N].metadata.managedFields.[N].manager
    string    Manager name
  items.[N].metadata.managedFields.[N].operation
    string    Operation type that causes this entry being created. The value can only be **Apply** or **Update**.
  items.[N].metadata.managedFields.[N].apiVersion
    string    Resource API version used by a manager for defining fields
  items.[N].metadata.managedFields.[N].time
    string    Timestamp when this entry was created or last updated
  items.[N].metadata.managedFields.[N].fieldsType
    string    Field structure format. The value is fixed at "FieldsV1".
  items.[N].metadata.managedFields.[N].fieldsV1
    object    Information about the managed fields
  items.[N].metadata.ownerReferences.[N].apiVersion
    string    API version of the referent
  items.[N].metadata.ownerReferences.[N].kind
    string    Type of the referent
  items.[N].metadata.ownerReferences.[N].name
    string    Name of the referent
  items.[N].metadata.ownerReferences.[N].uid
    string    UID of the referent
  items.[N].metadata.ownerReferences.[N].controller
    boolean    If the value is **true**, this reference points to the controller that manages the resource.
  items.[N].metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If the value is **true** and the owner has a finalizer named **foregroundDeletion**, the owner cannot be deleted until this reference is removed.
  items.[N].spec.volumes.[N]
    array<object>    List of storage volumes that can be mounted to a pod
  items.[N].spec.containers.[N]
    array<object>    List of service containers in a pod
  items.[N].spec.restartPolicy
    string    Container restart policy after failures
  items.[N].spec.terminationGracePeriodSeconds
    integer    The time to wait for a container to shut down gracefully before it is forcefully killed
  items.[N].spec.activeDeadlineSeconds
    integer    Maximum lifetime of a pod on a node
  items.[N].spec.dnsPolicy
    string    DNS policy
  items.[N].spec.nodeSelector.{*}
    string    Node selector, which is used to specify nodes where pods can be scheduled
  items.[N].spec.serviceAccountName
    string    Name of the ServiceAccount used to run a pod
  items.[N].spec.serviceAccount
    string    The ServiceAccount field of the earlier version for backward compatibility
  items.[N].spec.automountServiceAccountToken
    boolean    Whether the ServiceAccount token is automatically mounted to the pod
  items.[N].spec.nodeName
    string    Node where a pod should be scheduled
  items.[N].spec.securityContext
    object    Pod-level security context
  items.[N].spec.schedulerName
    string    Scheduler that will dispatch a pod
  items.[N].spec.tolerations.[N].key
    string    Key name of the taint to be tolerated
  items.[N].spec.tolerations.[N].operator
    string    Relationship between the key and value. The value can be **Exists** or **Equal**. The default value is **Equal**.
  items.[N].spec.tolerations.[N].value
    string    Taint value to be matched. When **Operator** is set to **Exists**, **Value** must be empty.
  items.[N].spec.tolerations.[N].effect
    string    Taint effect to be matched. The value can be **NoSchedule**, **PreferNoSchedule**, or **NoExecute**. If the value is empty, all effects are matched.
  items.[N].spec.tolerations.[N].tolerationSeconds
    integer    Duration during which a pod can tolerate a taint. This parameter is valid only for **NoExecute**.
  items.[N].spec.priority
    integer    Pod priority
  items.[N].spec.enableServiceLinks
    boolean    Whether the service information is injected into the environment variables of a pod
  items.[N].spec.preemptionPolicy
    string    Priority-based preemption policy
  items.[N].status.phase
    string    Where the pod is in its lifecycle. Options:
    - **Pending**: The pod has been accepted but is not ready.
    - **Running**: The pod has been bound to a node and at least one container is running.
    - **Succeeded**: All containers in the pod have been terminated and will not be restarted.
    - **Failed**: At least one container in the pod failed to be terminated.
    - **Unknown**: The pod status cannot be obtained.
  items.[N].status.hostIP
    string    IP address of the host where the pod is assigned
  items.[N].status.startTime
    string    Time at which the pod was acknowledged by kubelet
  items.[N].status.containerStatuses.[N].name
    string    Container name
  items.[N].status.containerStatuses.[N].state
    object    Current container status
  items.[N].status.containerStatuses.[N].lastState
    string    The status of a container after it has terminated
  items.[N].status.containerStatuses.[N].ready
    boolean    Whether a container passes the readiness probe
  items.[N].status.containerStatuses.[N].restartCount
    integer    The number of container restarts
  items.[N].status.containerStatuses.[N].image
    string    Name of the image for running a container
  items.[N].status.containerStatuses.[N].imageID
    string    ID of the image for running a container
  items.[N].status.containerStatuses.[N].started
    string    Whether a container has been started and is running stably
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "metadata": {
        "annotations": {
          "prometheus.io/port": "8080",
          "prometheus.io/scrape": "true"
        },
        "creationTimestamp": "2025-11-05T03:48:06Z",
        "generateName": "source-controller-97bdcd8cf-",
        "labels": {
          "app": "source-controller",
          "pod-template-hash": "97bdcd8cf",
          "release": "cceaddon-flux"
        },
        "managedFields": [
          {
            "apiVersion": "v1",
            "fieldsType": "FieldsV1",
            "manager": "kube-controller-manager",
            "operation": "Update",
            "time": "2025-11-05T03:48:06Z"
          },
          {
            "apiVersion": "v1",
            "fieldsType": "FieldsV1",
            "manager": "kubelet",
            "operation": "Update",
            "time": "2025-11-05T03:48:06Z"
          }
        ],
        "name": "source-controller-97bdcd8cf-5fs52",
        "namespace": "flux-system",
        "ownerReferences": [
          {
            "apiVersion": "apps/v1",
            "blockOwnerDeletion": true,
            "controller": true,
            "kind": "ReplicaSet",
            "name": "source-controller-97bdcd8cf",
            "uid": "4093b4f6-97db-41a7-9bc9-2855f12418a9"
          }
        ],
        "resourceVersion": "5273585",
        "uid": "590c9359-5812-49f2-9dd2-779ba0737f4b"
      },
      "spec": {
        "automountServiceAccountToken": true,
        "containers": [],
        "dnsPolicy": "ClusterFirst",
        "enableServiceLinks": true,
        "nodeName": "192.168.0.138",
        "preemptionPolicy": "PreemptLowerPriority",
        "priority": 0,
        "restartPolicy": "Always",
        "schedulerName": "default-scheduler",
        "securityContext": {
          "fsGroup": 10000,
          "runAsUser": 10000,
          "seccompProfile": {
            "type": "Unconfined"
          }
        },
        "serviceAccount": "source-controller",
        "serviceAccountName": "source-controller",
        "terminationGracePeriodSeconds": 10,
        "tolerations": [
          {
            "effect": "NoExecute",
            "key": "node.kubernetes.io/not-ready",
            "operator": "Exists",
            "tolerationSeconds": 300
          },
          {
            "effect": "NoExecute",
            "key": "node.kubernetes.io/unreachable",
            "operator": "Exists",
            "tolerationSeconds": 300
          }
        ],
        "volumes": []
      },
      "status": {
        "containerStatuses": [
          {
            "image": "xxxxxx",
            "imageID": "",
            "lastState": {},
            "name": "manager",
            "ready": false,
            "started": false,
            "state": {
              "waiting": {
                "reason": "ContainerCreating"
              }
            }
          }
        ],
        "hostIP": "192.168.0.138",
        "phase": "Pending",
        "startTime": "2025-11-05T03:48:06Z"
      }
    }
  ],
  "metadata": {}
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
