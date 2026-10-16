# ListPolicyJobs

This API is used to obtain the policy instance job list.

- Service: UCS (UCS)
- API Version: v1
- Request: `GET /v1/policy/jobs`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --kind
    optional    string    query    Job type. If no type is specified, the default value **EnablePolicy** will be used.
```

## Examples

```bash
hcloud UCS ListPolicyJobs --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].kind
    string    API type
  items.[N].apiVersion
    string    API version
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
  items.[N].spec.taskList.[N].kind
    string    API type
  items.[N].spec.taskList.[N].apiVersion
    string    API version
  items.[N].spec.taskList.[N].metadata.uid
    string    Resource ID
  items.[N].spec.taskList.[N].metadata.name
    string    Resource name
  items.[N].spec.taskList.[N].metadata.generateName
    string    If no name is provided, the server uses the prefix to generate a unique name.
  items.[N].spec.taskList.[N].metadata.namespace
    string    Namespace
  items.[N].spec.taskList.[N].metadata.labels.{*}
    string    Label
  items.[N].spec.taskList.[N].metadata.annotations.{*}
    string    Annotation
  items.[N].spec.taskList.[N].metadata.creationTimestamp
    string    Creation time
  items.[N].spec.taskList.[N].metadata.updateTimestamp
    string    Update time
  items.[N].spec.taskList.[N].metadata.resourceVersion
    string    Internal version of a resource
  items.[N].spec.taskList.[N].metadata.generation
    string    Generation of the desired resource state
  items.[N].spec.taskList.[N].metadata.managedFields.[N].manager
    string    Manager name
  items.[N].spec.taskList.[N].metadata.managedFields.[N].operation
    string    Operation type that causes this entry being created. The value can only be **Apply** or **Update**.
  items.[N].spec.taskList.[N].metadata.managedFields.[N].apiVersion
    string    Resource API version used by a manager for defining fields
  items.[N].spec.taskList.[N].metadata.managedFields.[N].time
    string    Timestamp when this entry was created or last updated
  items.[N].spec.taskList.[N].metadata.managedFields.[N].fieldsType
    string    Field structure format. The value is fixed at "FieldsV1".
  items.[N].spec.taskList.[N].metadata.managedFields.[N].fieldsV1
    object    Information about the managed fields
  items.[N].spec.taskList.[N].metadata.ownerReferences.[N].apiVersion
    string    API version of the referent
  items.[N].spec.taskList.[N].metadata.ownerReferences.[N].kind
    string    Type of the referent
  items.[N].spec.taskList.[N].metadata.ownerReferences.[N].name
    string    Name of the referent
  items.[N].spec.taskList.[N].metadata.ownerReferences.[N].uid
    string    UID of the referent
  items.[N].spec.taskList.[N].metadata.ownerReferences.[N].controller
    boolean    If the value is **true**, this reference points to the controller that manages the resource.
  items.[N].spec.taskList.[N].metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If the value is **true** and the owner has a finalizer named **foregroundDeletion**, the owner cannot be deleted until this reference is removed.
  items.[N].spec.taskList.[N].spec.jobID
    string    ID of the job that a task belongs to
  items.[N].spec.taskList.[N].spec.target
    string    Task target
  items.[N].spec.taskList.[N].spec.targetType
    string    Type of the target to be executed
  items.[N].spec.taskList.[N].spec.waitTimeOut
    integer    How long a task waits before being executed, in seconds
  items.[N].spec.taskList.[N].spec.type
    string    Task type
  items.[N].spec.taskList.[N].spec.runway
    string    Task execution mode. The value can be **parallel** or **serial**.
  items.[N].spec.taskList.[N].status.status
    string    Status
  items.[N].spec.taskList.[N].status.reason
    string    Reason for the current status
  items.[N].spec.taskList.[N].status.startTime
    string    Start time
  items.[N].spec.taskList.[N].status.finishTime
    string    End time
  items.[N].spec.domainID
    string    Domain ID of a user
  items.[N].spec.operation
    string    Operation. The value can be **create** or **retry**.
  items.[N].spec.waitTimeOut
    integer    Job waiting time, in seconds
  items.[N].spec.type
    string    Job type
  items.[N].spec.relatedObjects.{*}
    string    Related objects
  items.[N].spec.extendParam.{*}
    object    Extended parameters
  items.[N].status.status
    string    Job status. Options:
    - **Running**: The job is running.
    - **TimedOut**: The job execution timed out.
    - **Succeeded**: The job has been executed.
    - **Failed**: The job failed to be executed.
  items.[N].status.reason
    string    Reason
  items.[N].status.startTime
    string    Start time
  items.[N].status.finishTime
    string    End time
  kind
    string    API type
  apiVersion
    string    API version
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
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
    },
    {
      "apiVersion": "job.workflow.io/v1alpha1",
      "kind": "job",
      "metadata": {
        "creationTimestamp": "2025-11-10 07:23:12.442745 +0000 UTC",
        "name": "CreateConstraint_a6b24118",
        "uid": "5b0367b3-6651-4cef-8a4b-f93f377db5a4",
        "updateTimestamp": "2025-11-10 07:23:13.415506 +0000 UTC"
      },
      "spec": {
        "domainID": "05495693d180d3c90f9ec0171879f760",
        "extendParam": {
          "constraintID": "5044f128-0162-489a-b00f-3880c3f47832"
        },
        "operation": "create",
        "relatedObjects": {
          "fleet": "1bb7effb-2afc-4eb1-9818-8de8a2bd9c80"
        },
        "taskList": [
          {
            "apiVersion": "task.workflow.io/v1alpha1",
            "kind": "task",
            "metadata": {
              "creationTimestamp": "2025-11-10 07:23:12.451539 +0000 UTC",
              "name": "be72df63-7dfa-426d-acc9-6c426c4e979c",
              "uid": "866f323a-dbfa-4925-9324-f68c936c9992",
              "updateTimestamp": "2025-11-10 07:23:13.406122 +0000 UTC"
            },
            "spec": {
              "jobID": "5b0367b3-6651-4cef-8a4b-f93f377db5a4",
              "runway": "parallel",
              "target": "be72df63-7dfa-426d-acc9-6c426c4e979c",
              "targetType": "cluster",
              "type": "CreateConstraint",
              "waitTimeOut": 3600
            },
            "status": {
              "finishTime": "2025-11-10T15:23:12.808264+08:00",
              "startTime": "2025-11-10T15:23:12.60286+08:00",
              "status": "Succeeded"
            }
          }
        ],
        "type": "CreateConstraint",
        "waitTimeOut": 3600
      },
      "status": {
        "finishTime": "2025-11-10T15:23:13.414079+08:00",
        "startTime": "2025-11-10T15:23:12.455389+08:00",
        "status": "Succeeded"
      }
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
