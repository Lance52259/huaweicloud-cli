# CreateProxyUnitedWorkload

This API is used to create a federated workload.

- Service: UCS (UCS)
- API Version: v1
- Request: `POST /v1/clustergroups/{{clustergroupid}}/unitedworkload`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --clustergroupid
    required    string    path    Fleet ID
  --apiVersion
    optional    string    body    API version
  --kind
    optional    string    body    Resource type. Options:
    - **Deployment**: manages stateless applications.
    - **Service**: implements service discovery and load balancing.
    - **Ingress**: manages external HTTP/HTTPS access to services in a cluster.
    - **ConfigMap**: stores non-sensitive configuration data.
    - **Secret**: stores sensitive information.
    - **Job**: runs one-off tasks.
    - **StatefulSet**: manages stateful applications.
    - **DaemonSet**: runs a pod on each node.
    - **PersistentVolumeClaim**: requests and uses persistent storage resources.
  --metadata.annotations.{*}
    optional    string    body    Annotation
  --metadata.creationTimestamp
    optional    string    body    Creation time
  --metadata.generateName
    optional    string    body    If no name is provided, the server uses the prefix to generate a unique name.
  --metadata.generation
    optional    string    body    Generation of the desired resource state
  --metadata.labels.{*}
    optional    string    body    Label
  --metadata.managedFields.[N].apiVersion
    optional    string    body    Resource API version used by a manager for defining fields
  --metadata.managedFields.[N].fieldsType
    optional    string    body    Field structure format. The value is fixed at "FieldsV1".
  --metadata.managedFields.[N].fieldsV1
    optional    object    body    Information about the managed fields
  --metadata.managedFields.[N].manager
    optional    string    body    Manager name
  --metadata.managedFields.[N].operation
    optional    string    body    Operation type that causes this entry being created. The value can only be **Apply** or **Update**.
  --metadata.managedFields.[N].time
    optional    string    body    Timestamp when this entry was created or last updated
  --metadata.name
    optional    string    body    Resource name
  --metadata.namespace
    optional    string    body    Namespace
  --metadata.ownerReferences.[N].apiVersion
    optional    string    body    API version of the referent
  --metadata.ownerReferences.[N].blockOwnerDeletion
    optional    boolean    body    If the value is **true** and the owner has a finalizer named **foregroundDeletion**, the owner cannot be deleted until this reference is removed.
  --metadata.ownerReferences.[N].controller
    optional    boolean    body    If the value is **true**, this reference points to the controller that manages the resource.
  --metadata.ownerReferences.[N].kind
    optional    string    body    Type of the referent
  --metadata.ownerReferences.[N].name
    optional    string    body    Name of the referent
  --metadata.ownerReferences.[N].uid
    optional    string    body    UID of the referent
  --metadata.resourceVersion
    optional    string    body    Internal version of a resource
  --metadata.uid
    optional    string    body    Resource ID
  --metadata.updateTimestamp
    optional    string    body    Update time
  --overridePolicy.apiVersion
    optional    string    body    API version
  --overridePolicy.kind
    optional    string    body    API type. The value is fixed at **OverridePolicy**.
  --overridePolicy.spec.overriders
    optional    object    body    Override rule that will be applied to resources
  --overridePolicy.spec.resourceSelectors.[N].apiVersion
    optional    string    body    API version of the target resource
  --overridePolicy.spec.resourceSelectors.[N].kind
    optional    string    body    Type of the target resource
  --overridePolicy.spec.resourceSelectors.[N].name
    optional    string    body    Namespace of the target resource
  --overridePolicy.spec.resourceSelectors.[N].namespace
    optional    string    body    Name of the target resource
  --propagationPolicy.apiVersion
    optional    string    body    API version
  --propagationPolicy.kind
    optional    string    body    API type. The value is fixed at **PropagationPolicy**.
  --propagationPolicy.metadata.annotations.{*}
    optional    string    body    Annotation
  --propagationPolicy.metadata.creationTimestamp
    optional    string    body    Creation time
  --propagationPolicy.metadata.generateName
    optional    string    body    If no name is provided, the server uses the prefix to generate a unique name.
  --propagationPolicy.metadata.generation
    optional    string    body    Generation of the desired resource state
  --propagationPolicy.metadata.labels.{*}
    optional    string    body    Label
  --propagationPolicy.metadata.managedFields.[N].apiVersion
    optional    string    body    Resource API version used by a manager for defining fields
  --propagationPolicy.metadata.managedFields.[N].fieldsType
    optional    string    body    Field structure format. The value is fixed at "FieldsV1".
  --propagationPolicy.metadata.managedFields.[N].fieldsV1
    optional    object    body    Information about the managed fields
  --propagationPolicy.metadata.managedFields.[N].manager
    optional    string    body    Manager name
  --propagationPolicy.metadata.managedFields.[N].operation
    optional    string    body    Operation type that causes this entry being created. The value can only be **Apply** or **Update**.
  --propagationPolicy.metadata.managedFields.[N].time
    optional    string    body    Timestamp when this entry was created or last updated
  --propagationPolicy.metadata.name
    optional    string    body    Resource name
  --propagationPolicy.metadata.namespace
    optional    string    body    Namespace
  --propagationPolicy.metadata.ownerReferences.[N].apiVersion
    optional    string    body    API version of the referent
  --propagationPolicy.metadata.ownerReferences.[N].blockOwnerDeletion
    optional    boolean    body    If the value is **true** and the owner has a finalizer named **foregroundDeletion**, the owner cannot be deleted until this reference is removed.
  --propagationPolicy.metadata.ownerReferences.[N].controller
    optional    boolean    body    If the value is **true**, this reference points to the controller that manages the resource.
  --propagationPolicy.metadata.ownerReferences.[N].kind
    optional    string    body    Type of the referent
  --propagationPolicy.metadata.ownerReferences.[N].name
    optional    string    body    Name of the referent
  --propagationPolicy.metadata.ownerReferences.[N].uid
    optional    string    body    UID of the referent
  --propagationPolicy.metadata.resourceVersion
    optional    string    body    Internal version of a resource
  --propagationPolicy.metadata.uid
    optional    string    body    Resource ID
  --propagationPolicy.metadata.updateTimestamp
    optional    string    body    Update time
  --propagationPolicy.spec.placement.clusterAffinity.clusterNames.[N]
    optional    array<string>    body    List of cluster names to be selected
  --propagationPolicy.spec.placement.clusterAffinity.exclude.[N]
    optional    array<string>    body    List of cluster names to be excluded
  --propagationPolicy.spec.placement.clusterTolerations.[N].effect
    optional    string    body    Taint effect to be matched. The value can be **NoSchedule**, **PreferNoSchedule**, or **NoExecute**. If the value is empty, all effects are matched.
  --propagationPolicy.spec.placement.clusterTolerations.[N].key
    optional    string    body    Key name of the taint to be tolerated
  --propagationPolicy.spec.placement.clusterTolerations.[N].operator
    optional    string    body    Relationship between the key and value. The value can be **Exists** or **Equal**. The default value is **Equal**.
  --propagationPolicy.spec.placement.clusterTolerations.[N].tolerationSeconds
    optional    integer    body    Duration during which a pod can tolerate a taint. This parameter is valid only for **NoExecute**.
  --propagationPolicy.spec.placement.clusterTolerations.[N].value
    optional    string    body    Taint value to be matched. When **Operator** is set to **Exists**, **Value** must be empty.
  --propagationPolicy.spec.placement.replicaScheduling
    optional    object    body    The way how to allocate replicas across member clusters
  --propagationPolicy.spec.priority
    optional    integer    body    Policy priority. The default value is **0**.
  --propagationPolicy.spec.propagateDeps
    optional    boolean    body    Whether to automatically propagate the referent.
  --propagationPolicy.spec.resourceSelectors.[N].apiVersion
    optional    string    body    API version of the target resource
  --propagationPolicy.spec.resourceSelectors.[N].kind
    optional    string    body    Type of the target resource
  --propagationPolicy.spec.resourceSelectors.[N].name
    optional    string    body    Namespace of the target resource
  --propagationPolicy.spec.resourceSelectors.[N].namespace
    optional    string    body    Name of the target resource
  --propagationPolicy.spec.schedulerName
    optional    string    body    Scheduler name. The default value is **default-scheduler**.
  --resourceBinding.apiVersion
    optional    string    body    API version
  --resourceBinding.kind
    optional    string    body    API type. The value is fixed at **ResourceBinding**.
  --resourceBinding.metadata.annotations.{*}
    optional    string    body    Annotation
  --resourceBinding.metadata.creationTimestamp
    optional    string    body    Creation time
  --resourceBinding.metadata.generateName
    optional    string    body    If no name is provided, the server uses the prefix to generate a unique name.
  --resourceBinding.metadata.generation
    optional    string    body    Generation of the desired resource state
  --resourceBinding.metadata.labels.{*}
    optional    string    body    Label
  --resourceBinding.metadata.managedFields.[N].apiVersion
    optional    string    body    Resource API version used by a manager for defining fields
  --resourceBinding.metadata.managedFields.[N].fieldsType
    optional    string    body    Field structure format. The value is fixed at "FieldsV1".
  --resourceBinding.metadata.managedFields.[N].fieldsV1
    optional    object    body    Information about the managed fields
  --resourceBinding.metadata.managedFields.[N].manager
    optional    string    body    Manager name
  --resourceBinding.metadata.managedFields.[N].operation
    optional    string    body    Operation type that causes this entry being created. The value can only be **Apply** or **Update**.
  --resourceBinding.metadata.managedFields.[N].time
    optional    string    body    Timestamp when this entry was created or last updated
  --resourceBinding.metadata.name
    optional    string    body    Resource name
  --resourceBinding.metadata.namespace
    optional    string    body    Namespace
  --resourceBinding.metadata.ownerReferences.[N].apiVersion
    optional    string    body    API version of the referent
  --resourceBinding.metadata.ownerReferences.[N].blockOwnerDeletion
    optional    boolean    body    If the value is **true** and the owner has a finalizer named **foregroundDeletion**, the owner cannot be deleted until this reference is removed.
  --resourceBinding.metadata.ownerReferences.[N].controller
    optional    boolean    body    If the value is **true**, this reference points to the controller that manages the resource.
  --resourceBinding.metadata.ownerReferences.[N].kind
    optional    string    body    Type of the referent
  --resourceBinding.metadata.ownerReferences.[N].name
    optional    string    body    Name of the referent
  --resourceBinding.metadata.ownerReferences.[N].uid
    optional    string    body    UID of the referent
  --resourceBinding.metadata.resourceVersion
    optional    string    body    Internal version of a resource
  --resourceBinding.metadata.uid
    optional    string    body    Resource ID
  --resourceBinding.metadata.updateTimestamp
    optional    string    body    Update time
  --resourceBinding.spec.clusters.[N].name
    optional    string    body    Name of the target cluster
  --resourceBinding.spec.clusters.[N].replicas
    optional    string    body    The number of replicas created in a cluster
  --resourceBinding.spec.placement.clusterAffinity.clusterNames.[N]
    optional    array<string>    body    List of cluster names to be selected
  --resourceBinding.spec.placement.clusterAffinity.exclude.[N]
    optional    array<string>    body    List of cluster names to be excluded
  --resourceBinding.spec.placement.clusterTolerations.[N].effect
    optional    string    body    Taint effect to be matched. The value can be **NoSchedule**, **PreferNoSchedule**, or **NoExecute**. If the value is empty, all effects are matched.
  --resourceBinding.spec.placement.clusterTolerations.[N].key
    optional    string    body    Key name of the taint to be tolerated
  --resourceBinding.spec.placement.clusterTolerations.[N].operator
    optional    string    body    Relationship between the key and value. The value can be **Exists** or **Equal**. The default value is **Equal**.
  --resourceBinding.spec.placement.clusterTolerations.[N].tolerationSeconds
    optional    integer    body    Duration during which a pod can tolerate a taint. This parameter is valid only for **NoExecute**.
  --resourceBinding.spec.placement.clusterTolerations.[N].value
    optional    string    body    Taint value to be matched. When **Operator** is set to **Exists**, **Value** must be empty.
  --resourceBinding.spec.placement.replicaScheduling
    optional    object    body    The way how to allocate replicas across member clusters
  --resourceBinding.spec.propagateDeps
    optional    boolean    body    Whether to automatically propagate related resources
  --resourceBinding.spec.replicaRequirements
    optional    object    body    Requirements for each replica
  --resourceBinding.spec.replicas
    optional    integer    body    The number of replicas to be created
  --resourceBinding.spec.resource
    optional    object    body    Kubernetes resource reference to be propagated
  --resourceBinding.status.conditions.[N].lastTransitionTime
    optional    string    body    Last status update time
  --resourceBinding.status.conditions.[N].message
    optional    string    body    Status information
  --resourceBinding.status.conditions.[N].observedgeneration
    optional    integer    body    Version of a status object
  --resourceBinding.status.conditions.[N].reason
    optional    string    body    Cause of status
  --resourceBinding.status.conditions.[N].status
    optional    string    body    Status
  --resourceBinding.status.conditions.[N].type
    optional    string    body    Status type
  --resourceBinding.status.schedulerObservedGeneration
    optional    integer    body    Generation of the resource observed by the scheduler
  --template
    optional    object    body    Application template to be deployed
```

## Examples

1. Run `hcloud UCS CreateProxyUnitedWorkload --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS CreateProxyUnitedWorkload --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "apiVersion": "value",
    "kind": "value",
    "metadata": {
      "annotations": {
        "{*}": "value"
      },
      "creationTimestamp": "value",
      "generateName": "value",
      "generation": "value",
      "labels": {
        "{*}": "value"
      },
      "managedFields": [
        {
          "apiVersion": "value",
          "fieldsType": "value",
          "fieldsV1": "value",
          "manager": "value",
          "operation": "value",
          "time": "value"
        }
      ],
      "name": "value",
      "namespace": "value",
      "ownerReferences": [
        {
          "apiVersion": "value",
          "blockOwnerDeletion": true,
          "controller": true,
          "kind": "value",
          "name": "value",
          "uid": "value"
        }
      ],
      "resourceVersion": "value",
      "uid": "value",
      "updateTimestamp": "value"
    },
    "overridePolicy": {
      "apiVersion": "value",
      "kind": "value",
      "spec": {
        "overriders": "value",
        "resourceSelectors": [
          {
            "apiVersion": "value",
            "kind": "value",
            "name": "value",
            "namespace": "value"
          }
        ]
      }
    },
    "propagationPolicy": {
      "apiVersion": "value",
      "kind": "value",
      "metadata": {
        "annotations": {
          "{*}": "value"
        },
        "creationTimestamp": "value",
        "generateName": "value",
        "generation": "value",
        "labels": {
          "{*}": "value"
        },
        "managedFields": [
          {
            "apiVersion": "value",
            "fieldsType": "value",
            "fieldsV1": "value",
            "manager": "value",
            "operation": "value",
            "time": "value"
          }
        ],
        "name": "value",
        "namespace": "value",
        "ownerReferences": [
          {
            "apiVersion": "value",
            "blockOwnerDeletion": true,
            "controller": true,
            "kind": "value",
            "name": "value",
            "uid": "value"
          }
        ],
        "resourceVersion": "value",
        "uid": "value",
        "updateTimestamp": "value"
      },
      "spec": {
        "placement": {
          "clusterAffinity": {
            "clusterNames": [
              {}
            ],
            "exclude": [
              {}
            ]
          },
          "clusterTolerations": [
            {
              "effect": "value",
              "key": "value",
              "operator": "value",
              "tolerationSeconds": 1,
              "value": "value"
            }
          ],
          "replicaScheduling": "value"
        },
        "priority": 1,
        "propagateDeps": true,
        "resourceSelectors": [
          {
            "apiVersion": "value",
            "kind": "value",
            "name": "value",
            "namespace": "value"
          }
        ],
        "schedulerName": "value"
      }
    },
    "resourceBinding": {
      "apiVersion": "value",
      "kind": "value",
      "metadata": {
        "annotations": {
          "{*}": "value"
        },
        "creationTimestamp": "value",
        "generateName": "value",
        "generation": "value",
        "labels": {
          "{*}": "value"
        },
        "managedFields": [
          {
            "apiVersion": "value",
            "fieldsType": "value",
            "fieldsV1": "value",
            "manager": "value",
            "operation": "value",
            "time": "value"
          }
        ],
        "name": "value",
        "namespace": "value",
        "ownerReferences": [
          {
            "apiVersion": "value",
            "blockOwnerDeletion": true,
            "controller": true,
            "kind": "value",
            "name": "value",
            "uid": "value"
          }
        ],
        "resourceVersion": "value",
        "uid": "value",
        "updateTimestamp": "value"
      },
      "spec": {
        "clusters": [
          {
            "name": "value",
            "replicas": "value"
          }
        ],
        "placement": {
          "clusterAffinity": {
            "clusterNames": [
              {}
            ],
            "exclude": [
              {}
            ]
          },
          "clusterTolerations": [
            {
              "effect": "value",
              "key": "value",
              "operator": "value",
              "tolerationSeconds": 1,
              "value": "value"
            }
          ],
          "replicaScheduling": "value"
        },
        "propagateDeps": true,
        "replicaRequirements": "value",
        "replicas": 1,
        "resource": "value"
      },
      "status": {
        "conditions": [
          {
            "lastTransitionTime": "value",
            "message": "value",
            "observedgeneration": 1,
            "reason": "value",
            "status": "value",
            "type": "value"
          }
        ],
        "schedulerObservedGeneration": 1
      }
    },
    "template": "value"
  },
  "path": {
    "clustergroupid": "value"
  }
}
```

```bash
hcloud UCS CreateProxyUnitedWorkload --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
