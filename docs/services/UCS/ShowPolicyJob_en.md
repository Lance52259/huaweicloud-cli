# ShowPolicyJob

This API is used to obtain the job related to a specific policy instance.

- Service: UCS (UCS)
- API Version: v1
- Request: `GET /v1/policy/jobs/{{jobid}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --jobid
    required    string    path    Job ID
```

## Examples

```bash
hcloud UCS ShowPolicyJob --cli-profile=profileName --jobid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  kind
    string    API type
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
  spec.taskList.[N].kind
    string    API type
  spec.taskList.[N].apiVersion
    string    API version
  spec.taskList.[N].metadata.uid
    string    Resource ID
  spec.taskList.[N].metadata.name
    string    Resource name
  spec.taskList.[N].metadata.generateName
    string    If no name is provided, the server uses the prefix to generate a unique name.
  spec.taskList.[N].metadata.namespace
    string    Namespace
  spec.taskList.[N].metadata.labels.{*}
    string    Label
  spec.taskList.[N].metadata.annotations.{*}
    string    Annotation
  spec.taskList.[N].metadata.creationTimestamp
    string    Creation time
  spec.taskList.[N].metadata.updateTimestamp
    string    Update time
  spec.taskList.[N].metadata.resourceVersion
    string    Internal version of a resource
  spec.taskList.[N].metadata.generation
    string    Generation of the desired resource state
  spec.taskList.[N].metadata.managedFields.[N].manager
    string    Manager name
  spec.taskList.[N].metadata.managedFields.[N].operation
    string    Operation type that causes this entry being created. The value can only be **Apply** or **Update**.
  spec.taskList.[N].metadata.managedFields.[N].apiVersion
    string    Resource API version used by a manager for defining fields
  spec.taskList.[N].metadata.managedFields.[N].time
    string    Timestamp when this entry was created or last updated
  spec.taskList.[N].metadata.managedFields.[N].fieldsType
    string    Field structure format. The value is fixed at "FieldsV1".
  spec.taskList.[N].metadata.managedFields.[N].fieldsV1
    object    Information about the managed fields
  spec.taskList.[N].metadata.ownerReferences.[N].apiVersion
    string    API version of the referent
  spec.taskList.[N].metadata.ownerReferences.[N].kind
    string    Type of the referent
  spec.taskList.[N].metadata.ownerReferences.[N].name
    string    Name of the referent
  spec.taskList.[N].metadata.ownerReferences.[N].uid
    string    UID of the referent
  spec.taskList.[N].metadata.ownerReferences.[N].controller
    boolean    If the value is **true**, this reference points to the controller that manages the resource.
  spec.taskList.[N].metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If the value is **true** and the owner has a finalizer named **foregroundDeletion**, the owner cannot be deleted until this reference is removed.
  spec.taskList.[N].spec.jobID
    string    ID of the job that a task belongs to
  spec.taskList.[N].spec.target
    string    Task target
  spec.taskList.[N].spec.targetType
    string    Type of the target to be executed
  spec.taskList.[N].spec.waitTimeOut
    integer    How long a task waits before being executed, in seconds
  spec.taskList.[N].spec.type
    string    Task type
  spec.taskList.[N].spec.runway
    string    Task execution mode. The value can be **parallel** or **serial**.
  spec.taskList.[N].status.status
    string    Status
  spec.taskList.[N].status.reason
    string    Reason for the current status
  spec.taskList.[N].status.startTime
    string    Start time
  spec.taskList.[N].status.finishTime
    string    End time
  spec.domainID
    string    Domain ID of a user
  spec.operation
    string    Operation. The value can be **create** or **retry**.
  spec.waitTimeOut
    integer    Job waiting time, in seconds
  spec.type
    string    Job type
  spec.relatedObjects.{*}
    string    Related objects
  spec.extendParam.{*}
    object    Extended parameters
  status.status
    string    Job status. Options:
    - **Running**: The job is running.
    - **TimedOut**: The job execution timed out.
    - **Succeeded**: The job has been executed.
    - **Failed**: The job failed to be executed.
  status.reason
    string    Reason
  status.startTime
    string    Start time
  status.finishTime
    string    End time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "job.workflow.io/v1alpha1",
  "kind": "job",
  "metadata": {
    "creationTimestamp": "2025-11-10 07:24:03.529155 +0000 UTC",
    "name": "UpdateConstraint_2ea2e874",
    "uid": "c7678551-1f7e-4699-9ea1-3baa2d32f552",
    "updateTimestamp": "2025-11-10 07:24:08.526889 +0000 UTC"
  },
  "spec": {
    "domainID": "05495693d180d3c90f9ec0171879f760",
    "extendParam": {
      "constraintID": "eb6e4196-1508-49d3-98a5-ee656d146c4f"
    },
    "operation": "create",
    "taskList": [
      {
        "apiVersion": "task.workflow.io/v1alpha1",
        "kind": "task",
        "metadata": {
          "creationTimestamp": "2025-11-10 07:24:03.536701 +0000 UTC",
          "name": "be72df63-7dfa-426d-acc9-6c426c4e979c",
          "uid": "b387d7e9-b99f-4914-acf6-cd666b7473aa",
          "updateTimestamp": "2025-11-10 07:24:08.513561 +0000 UTC"
        },
        "spec": {
          "jobID": "c7678551-1f7e-4699-9ea1-3baa2d32f552",
          "runway": "parallel",
          "target": "be72df63-7dfa-426d-acc9-6c426c4e979c",
          "targetType": "cluster",
          "type": "UpdateConstraint",
          "waitTimeOut": 3600
        },
        "status": {
          "finishTime": "2025-11-10T15:24:04.689462+08:00",
          "startTime": "2025-11-10T15:24:03.553733+08:00",
          "status": "Succeeded"
        }
      }
    ],
    "type": "UpdateConstraint",
    "waitTimeOut": 3600
  },
  "status": {
    "finishTime": "2025-11-10T15:24:08.524767+08:00",
    "startTime": "2025-11-10T15:24:03.540316+08:00",
    "status": "Succeeded"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
