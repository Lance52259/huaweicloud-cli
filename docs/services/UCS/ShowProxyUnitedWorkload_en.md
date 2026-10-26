# ShowProxyUnitedWorkload

This API is used to query a federated workload.

- Service: UCS (UCS)
- API Version: v1
- Request: `GET /v1/clustergroups/{{clustergroupid}}/unitedworkload`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --clustergroupid
    required    string    path    Fleet ID
  --kind
    required    string    query    Workload type
  --name
    optional    string    query    Workload name
  --namespace
    optional    string    query    Namespace
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud UCS ShowProxyUnitedWorkload --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS ShowProxyUnitedWorkload --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "clustergroupid": "value"
  },
  "query": {
    "kind": "value",
    "name": "value",
    "namespace": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud UCS ShowProxyUnitedWorkload --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  kind
    string    Resource type. Options:
    - **Deployment**: manages stateless applications.
    - **Service**: implements service discovery and load balancing.
    - **Ingress**: manages external HTTP/HTTPS access to services in a cluster.
    - **ConfigMap**: stores non-sensitive configuration data.
    - **Secret**: stores sensitive information.
    - **Job**: runs one-off tasks.
    - **StatefulSet**: manages stateful applications.
    - **DaemonSet**: runs a pod on each node.
    - **PersistentVolumeClaim**: requests and uses persistent storage resources.
  apiVersion
    string    API version
  metadata.uid
    string    Resource ID
  metadata.name
    string    Resource name
  metadata.generateName
    string    If no name is provided, the server uses the prefix to generate a unique name.
  metadata.namespace
    string    Namespace
  metadata.labels.{*}
    string    Label
  metadata.annotations.{*}
    string    Annotation
  metadata.creationTimestamp
    string    Creation time
  metadata.updateTimestamp
    string    Update time
  metadata.resourceVersion
    string    Internal version of a resource
  metadata.generation
    string    Generation of the desired resource state
  metadata.managedFields.[N].manager
    string    Manager name
  metadata.managedFields.[N].operation
    string    Operation type that causes this entry being created. The value can only be **Apply** or **Update**.
  metadata.managedFields.[N].apiVersion
    string    Resource API version used by a manager for defining fields
  metadata.managedFields.[N].time
    string    Timestamp when this entry was created or last updated
  metadata.managedFields.[N].fieldsType
    string    Field structure format. The value is fixed at "FieldsV1".
  metadata.managedFields.[N].fieldsV1
    object    Information about the managed fields
  metadata.ownerReferences.[N].apiVersion
    string    API version of the referent
  metadata.ownerReferences.[N].kind
    string    Type of the referent
  metadata.ownerReferences.[N].name
    string    Name of the referent
  metadata.ownerReferences.[N].uid
    string    UID of the referent
  metadata.ownerReferences.[N].controller
    boolean    If the value is **true**, this reference points to the controller that manages the resource.
  metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If the value is **true** and the owner has a finalizer named **foregroundDeletion**, the owner cannot be deleted until this reference is removed.
  template
    object    Application template to be deployed
  propagationPolicy.kind
    string    API type. The value is fixed at **PropagationPolicy**.
  propagationPolicy.apiVersion
    string    API version
  propagationPolicy.metadata.uid
    string    Resource ID
  propagationPolicy.metadata.name
    string    Resource name
  propagationPolicy.metadata.generateName
    string    If no name is provided, the server uses the prefix to generate a unique name.
  propagationPolicy.metadata.namespace
    string    Namespace
  propagationPolicy.metadata.labels.{*}
    string    Label
  propagationPolicy.metadata.annotations.{*}
    string    Annotation
  propagationPolicy.metadata.creationTimestamp
    string    Creation time
  propagationPolicy.metadata.updateTimestamp
    string    Update time
  propagationPolicy.metadata.resourceVersion
    string    Internal version of a resource
  propagationPolicy.metadata.generation
    string    Generation of the desired resource state
  propagationPolicy.metadata.managedFields.[N].manager
    string    Manager name
  propagationPolicy.metadata.managedFields.[N].operation
    string    Operation type that causes this entry being created. The value can only be **Apply** or **Update**.
  propagationPolicy.metadata.managedFields.[N].apiVersion
    string    Resource API version used by a manager for defining fields
  propagationPolicy.metadata.managedFields.[N].time
    string    Timestamp when this entry was created or last updated
  propagationPolicy.metadata.managedFields.[N].fieldsType
    string    Field structure format. The value is fixed at "FieldsV1".
  propagationPolicy.metadata.managedFields.[N].fieldsV1
    object    Information about the managed fields
  propagationPolicy.metadata.ownerReferences.[N].apiVersion
    string    API version of the referent
  propagationPolicy.metadata.ownerReferences.[N].kind
    string    Type of the referent
  propagationPolicy.metadata.ownerReferences.[N].name
    string    Name of the referent
  propagationPolicy.metadata.ownerReferences.[N].uid
    string    UID of the referent
  propagationPolicy.metadata.ownerReferences.[N].controller
    boolean    If the value is **true**, this reference points to the controller that manages the resource.
  propagationPolicy.metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If the value is **true** and the owner has a finalizer named **foregroundDeletion**, the owner cannot be deleted until this reference is removed.
  propagationPolicy.spec.resourceSelectors.[N].apiVersion
    string    API version of the target resource
  propagationPolicy.spec.resourceSelectors.[N].kind
    string    Type of the target resource
  propagationPolicy.spec.resourceSelectors.[N].namespace
    string    Name of the target resource
  propagationPolicy.spec.resourceSelectors.[N].name
    string    Namespace of the target resource
  propagationPolicy.spec.propagateDeps
    boolean    Whether to automatically propagate the referent.
  propagationPolicy.spec.placement.clusterAffinity.clusterNames.[N]
    array<string>    List of cluster names to be selected
  propagationPolicy.spec.placement.clusterAffinity.exclude.[N]
    array<string>    List of cluster names to be excluded
  propagationPolicy.spec.placement.clusterTolerations.[N].key
    string    Key name of the taint to be tolerated
  propagationPolicy.spec.placement.clusterTolerations.[N].operator
    string    Relationship between the key and value. The value can be **Exists** or **Equal**. The default value is **Equal**.
  propagationPolicy.spec.placement.clusterTolerations.[N].value
    string    Taint value to be matched. When **Operator** is set to **Exists**, **Value** must be empty.
  propagationPolicy.spec.placement.clusterTolerations.[N].effect
    string    Taint effect to be matched. The value can be **NoSchedule**, **PreferNoSchedule**, or **NoExecute**. If the value is empty, all effects are matched.
  propagationPolicy.spec.placement.clusterTolerations.[N].tolerationSeconds
    integer    Duration during which a pod can tolerate a taint. This parameter is valid only for **NoExecute**.
  propagationPolicy.spec.placement.replicaScheduling
    object    The way how to allocate replicas across member clusters
  propagationPolicy.spec.priority
    integer    Policy priority. The default value is **0**.
  propagationPolicy.spec.schedulerName
    string    Scheduler name. The default value is **default-scheduler**.
  overridePolicy.kind
    string    API type. The value is fixed at **OverridePolicy**.
  overridePolicy.apiVersion
    string    API version
  overridePolicy.spec.resourceSelectors.[N].apiVersion
    string    API version of the target resource
  overridePolicy.spec.resourceSelectors.[N].kind
    string    Type of the target resource
  overridePolicy.spec.resourceSelectors.[N].namespace
    string    Name of the target resource
  overridePolicy.spec.resourceSelectors.[N].name
    string    Namespace of the target resource
  overridePolicy.spec.overriders
    object    Override rule that will be applied to resources
  resourceBinding.kind
    string    API type. The value is fixed at **ResourceBinding**.
  resourceBinding.apiVersion
    string    API version
  resourceBinding.metadata.uid
    string    Resource ID
  resourceBinding.metadata.name
    string    Resource name
  resourceBinding.metadata.generateName
    string    If no name is provided, the server uses the prefix to generate a unique name.
  resourceBinding.metadata.namespace
    string    Namespace
  resourceBinding.metadata.labels.{*}
    string    Label
  resourceBinding.metadata.annotations.{*}
    string    Annotation
  resourceBinding.metadata.creationTimestamp
    string    Creation time
  resourceBinding.metadata.updateTimestamp
    string    Update time
  resourceBinding.metadata.resourceVersion
    string    Internal version of a resource
  resourceBinding.metadata.generation
    string    Generation of the desired resource state
  resourceBinding.metadata.managedFields.[N].manager
    string    Manager name
  resourceBinding.metadata.managedFields.[N].operation
    string    Operation type that causes this entry being created. The value can only be **Apply** or **Update**.
  resourceBinding.metadata.managedFields.[N].apiVersion
    string    Resource API version used by a manager for defining fields
  resourceBinding.metadata.managedFields.[N].time
    string    Timestamp when this entry was created or last updated
  resourceBinding.metadata.managedFields.[N].fieldsType
    string    Field structure format. The value is fixed at "FieldsV1".
  resourceBinding.metadata.managedFields.[N].fieldsV1
    object    Information about the managed fields
  resourceBinding.metadata.ownerReferences.[N].apiVersion
    string    API version of the referent
  resourceBinding.metadata.ownerReferences.[N].kind
    string    Type of the referent
  resourceBinding.metadata.ownerReferences.[N].name
    string    Name of the referent
  resourceBinding.metadata.ownerReferences.[N].uid
    string    UID of the referent
  resourceBinding.metadata.ownerReferences.[N].controller
    boolean    If the value is **true**, this reference points to the controller that manages the resource.
  resourceBinding.metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If the value is **true** and the owner has a finalizer named **foregroundDeletion**, the owner cannot be deleted until this reference is removed.
  resourceBinding.spec.resource
    object    Kubernetes resource reference to be propagated
  resourceBinding.spec.propagateDeps
    boolean    Whether to automatically propagate related resources
  resourceBinding.spec.replicaRequirements
    object    Requirements for each replica
  resourceBinding.spec.replicas
    integer    The number of replicas to be created
  resourceBinding.spec.placement.clusterAffinity.clusterNames.[N]
    array<string>    List of cluster names to be selected
  resourceBinding.spec.placement.clusterAffinity.exclude.[N]
    array<string>    List of cluster names to be excluded
  resourceBinding.spec.placement.clusterTolerations.[N].key
    string    Key name of the taint to be tolerated
  resourceBinding.spec.placement.clusterTolerations.[N].operator
    string    Relationship between the key and value. The value can be **Exists** or **Equal**. The default value is **Equal**.
  resourceBinding.spec.placement.clusterTolerations.[N].value
    string    Taint value to be matched. When **Operator** is set to **Exists**, **Value** must be empty.
  resourceBinding.spec.placement.clusterTolerations.[N].effect
    string    Taint effect to be matched. The value can be **NoSchedule**, **PreferNoSchedule**, or **NoExecute**. If the value is empty, all effects are matched.
  resourceBinding.spec.placement.clusterTolerations.[N].tolerationSeconds
    integer    Duration during which a pod can tolerate a taint. This parameter is valid only for **NoExecute**.
  resourceBinding.spec.placement.replicaScheduling
    object    The way how to allocate replicas across member clusters
  resourceBinding.spec.clusters.[N].name
    string    Name of the target cluster
  resourceBinding.spec.clusters.[N].replicas
    string    The number of replicas created in a cluster
  resourceBinding.status.schedulerObservedGeneration
    integer    Generation of the resource observed by the scheduler
  resourceBinding.status.conditions.[N].type
    string    Status type
  resourceBinding.status.conditions.[N].status
    string    Status
  resourceBinding.status.conditions.[N].observedgeneration
    integer    Version of a status object
  resourceBinding.status.conditions.[N].lastTransitionTime
    string    Last status update time
  resourceBinding.status.conditions.[N].reason
    string    Cause of status
  resourceBinding.status.conditions.[N].message
    string    Status information
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n\t\"kind\": \"Deployment\",\n\t\"apiVersion\": \"apps/v1\",\n\t\"metadata\": {\n\t\t\"name\": \"test1111111\",\n\t\t\"namespace\": \"default\",\n\t\t\"creationTimestamp\": null\n\t},\n\t\"template\": {},\n\t\"propagationPolicy\": {\n\t\t\"kind\": \"PropagationPolicy\",\n\t\t\"apiVersion\": \"policy.karmada.io/v1alpha1\",\n\t\t\"metadata\": {\n\t\t\t\"name\": \"test1111111-deployment\",\n\t\t\t\"namespace\": \"default\",\n\t\t\t\"uid\": \"ba1c3027-0084-4194-9cb9-e29adaf88712\",\n\t\t\t\"resourceVersion\": \"62874\",\n\t\t\t\"generation\": 2,\n\t\t\t\"creationTimestamp\": \"2025-10-30T13:03:02Z\",\n\t\t\t\"labels\": {\n\t\t\t\t\"propagationpolicy.karmada.io/permanent-id\": \"51b25f78-1c19-4e0b-82b2-93a7f92b01f8\"\n\t\t\t},\n\t\t\t\"finalizers\": [\n\t\t\t\t\"karmada.io/propagation-policy-controller\"\n\t\t\t]\n\t\t},\n\t\t\"spec\": {\n\t\t\t\"resourceSelectors\": [\n\t\t\t\t{\n\t\t\t\t\t\"apiVersion\": \"apps/v1\",\n\t\t\t\t\t\"kind\": \"Deployment\",\n\t\t\t\t\t\"namespace\": \"default\",\n\t\t\t\t\t\"name\": \"test1111111\"\n\t\t\t\t}\n\t\t\t],\n\t\t\t\"propagateDeps\": true,\n\t\t\t\"placement\": {\n\t\t\t\t\"clusterAffinity\": {\n\t\t\t\t\t\"clusterNames\": [\n\t\t\t\t\t\t\"test\"\n\t\t\t\t\t]\n\t\t\t\t},\n\t\t\t\t\"clusterTolerations\": [\n\t\t\t\t\t{\n\t\t\t\t\t\t\"key\": \"cluster.karmada.io/not-ready\",\n\t\t\t\t\t\t\"operator\": \"Exists\"\n\t\t\t\t\t}\n\t\t\t\t]\n\t\t\t},\n\t\t\t\"priority\": 0,\n\t\t\t\"schedulerName\": \"default-scheduler\"\n\t\t}\n\t},\n\t\"overridePolicy\": {\n\t\t\"kind\": \"OverridePolicy\",\n\t\t\"apiVersion\": \"policy.karmada.io/v1alpha1\",\n\t\t\"metadata\": {\n\t\t\t\"name\": \"test1111111-deployment\",\n\t\t\t\"namespace\": \"default\",\n\t\t\t\"uid\": \"9def0688-474c-4cb9-bdaa-55ddb689e76c\",\n\t\t\t\"resourceVersion\": \"60554\",\n\t\t\t\"generation\": 1,\n\t\t\t\"creationTimestamp\": \"2025-10-30T13:03:02Z\"\n\t\t},\n\t\t\"spec\": {\n\t\t\t\"resourceSelectors\": [\n\t\t\t\t{\n\t\t\t\t\t\"apiVersion\": \"apps/v1\",\n\t\t\t\t\t\"kind\": \"Deployment\",\n\t\t\t\t\t\"namespace\": \"default\",\n\t\t\t\t\t\"name\": \"test1111111\"\n\t\t\t\t}\n\t\t\t],\n\t\t\t\"overriders\": {}\n\t\t}\n\t},\n\t\"resourceBinding\": {\n\t\t\"kind\": \"ResourceBinding\",\n\t\t\"apiVersion\": \"work.karmada.io/v1alpha2\",\n\t\t\"metadata\": {\n\t\t\t\"name\": \"test1111111-deployment\",\n\t\t\t\"namespace\": \"default\",\n\t\t\t\"uid\": \"ae97e9db-3550-4ef8-b737-191ea87a7fa1\",\n\t\t\t\"resourceVersion\": \"86599\",\n\t\t\t\"generation\": 13,\n\t\t\t\"creationTimestamp\": \"2025-10-30T13:03:03Z\",\n\t\t\t\"labels\": {\n\t\t\t\t\"propagationpolicy.karmada.io/name\": \"test1111111-deployment\",\n\t\t\t\t\"propagationpolicy.karmada.io/namespace\": \"default\"\n\t\t\t},\n\t\t\t\"ownerReferences\": [\n\t\t\t\t{\n\t\t\t\t\t\"apiVersion\": \"apps/v1\",\n\t\t\t\t\t\"kind\": \"Deployment\",\n\t\t\t\t\t\"name\": \"test1111111\",\n\t\t\t\t\t\"uid\": \"84cffd49-f561-4214-afcd-e58dae2670bb\",\n\t\t\t\t\t\"controller\": true,\n\t\t\t\t\t\"blockOwnerDeletion\": true\n\t\t\t\t}\n\t\t\t],\n\t\t\t\"finalizers\": [\n\t\t\t\t\"karmada.io/binding-controller\",\n\t\t\t\t\"karmada.io/binding-dependencies-distributor\"\n\t\t\t],\n\t\t},\n\t\t\"spec\": {\n\t\t\t\"resource\": {\n\t\t\t\t\"apiVersion\": \"apps/v1\",\n\t\t\t\t\"kind\": \"Deployment\",\n\t\t\t\t\"namespace\": \"default\",\n\t\t\t\t\"name\": \"test1111111\",\n\t\t\t\t\"uid\": \"84cffd49-f561-4214-afcd-e58dae2670bb\",\n\t\t\t\t\"resourceVersion\": \"69362\"\n\t\t\t},\n\t\t\t\"propagateDeps\": true,\n\t\t\t\"replicaRequirements\": {},\n\t\t\t\"replicas\": 1,\n\t\t\t\"clusters\": [\n\t\t\t\t{\n\t\t\t\t\t\"name\": \"test\",\n\t\t\t\t\t\"replicas\": 1\n\t\t\t\t}\n\t\t\t],\n\t\t\t\"placement\": {\n\t\t\t\t\"clusterAffinity\": {\n\t\t\t\t\t\"clusterNames\": [\n\t\t\t\t\t\t\"test\"\n\t\t\t\t\t]\n\t\t\t\t}\n\t\t\t},\n\t\t\t\"schedulerName\": \"default-scheduler\"\n\t\t},\n\t\t\"status\": {\n\t\t\t\"schedulerObservedGeneration\": 13,\n\t\t\t\"conditions\": [\n\t\t\t\t{\n\t\t\t\t\t\"type\": \"FullyApplied\",\n\t\t\t\t\t\"status\": \"True\",\n\t\t\t\t\t\"lastTransitionTime\": \"2025-10-30T14:23:19Z\",\n\t\t\t\t\t\"reason\": \"FullyAppliedSuccess\",\n\t\t\t\t\t\"message\": \"All works have been successfully applied\"\n\t\t\t\t}\n\t\t\t]\n\t\t}\n\t}\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
