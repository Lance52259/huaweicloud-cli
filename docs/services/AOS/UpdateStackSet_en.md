# UpdateStackSet

UpdateStackSet

This API updates stack set attributes based on the information provided by the user. One or more of the following attributes can be updated: stack_set_description, initial_stack_description, administration_agency_name, and managed_agency_name.

This API updates only the fields contained in the information provided by the user.

Note:
  * Note: All attributes are overwritten once updated. New parameters will overwrite original attributes of a stack.
  * administration_agency_name and managed_agency_name can be updated only when permission_model is set to self_managed.
  * If the stack set is in the OPERATION_IN_PROGRESS state, the stack set cannot be updated.

- Service: AOS (AOS)
- API Version: v1
- Request: `PATCH /v1/stack-sets/{{stack_set_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --Client-Request-Id
    required    string    header    Unique request ID. It is specified by a user and is used to locate a request. UUID is recommended.
  --stack_set_name
    required    string    path    Stack set name. The name is unique within its domain (domain_id) and region. Only letters, digits, underscores (_), and hyphens (-) are allowed. The name is case-sensitive and must start with a letter.
  --administration_agency_name
    optional    string    body    Administration agency names.
    
    RFS uses this agency to obtain permissions that a member account grants to a management account.
    
    This agency must contain the iam:tokens:assume permission to subsequently obtain the managed agency credentials. If it is not included, adding or deploying instances will fail.
    
    When you define SELF_MANAGED permissions, you must specify either administration_agency_name or administration_agency_urn, but not both.
    
    You are advised to specify administration_agency_urn when using a trust agency. administration_agency_name only receives agency names. If trust agency names are assigned to administration_agency_name, template fails to be deployed.
    
    Do not specify this parameter when SERVICE_MANAGED permissions are used. Otherwise, error code 400 is returned.
  --administration_agency_urn
    optional    string    body    Administration agency URNs.
    
    RFS uses this agency to obtain permissions that a member account grants to a management account.
    
    This agency must contain the sts:tokens:assume permission to subsequently obtain the managed agency credentials. If it is not included, adding or deploying instances will fail.
    
    When you define SELF_MANAGED permissions, you must specify either administration_agency_name or administration_agency_urn, but not both.
    
    You are advised to specify administration_agency_urn when using a trust agency. administration_agency_name only receives agency names. If trust agency names are assigned to administration_agency_name, template fails to be deployed.
    
    Do not specify this parameter when SERVICE_MANAGED permissions are used. Otherwise, error code 400 is returned.
  --call_identity
    optional    string    body    This parameter is only supported when the stack set permission model is SERVICE_MANAGED. Specify whether you are acting as an account administrator in the organization's management account or as a delegated administrator in a member account. By default, SELF is specified.
    Use SELF for stack sets with self-managed permissions.
    
    No matter what call identity is specified, the stack set involved in request is always belonging to management account.
      * `SELF` - Invoked as to the management account.
      * `DELEGATED_ADMIN` - Invoked as a delegated administrator account. User account must be registered as a delegated administrator in the management account.
  --initial_stack_description
    optional    string    body    Description of stacks that is being initialized. It can be used to identify stacks managed by a stack set.
    
    This description is used for stacks in the stack set only when they are created. To update the description of stacks that is being initialized, call the UpdateStackSet API.
    
    If the stack set description is updated later, the managed stack description will not be updated synchronously.
  --managed_agency_name
    optional    string    body    Name of the managed agency.
    
    RFS uses this agency to obtain the permissions required for deploying resources.
    
    The names of the agencies that different member accounts grants to the management account must be the same. Currently, different agency permissions cannot be defined based on different providers.
    
    This parameter must be specified when SELF_MANAGED permissions are defined. Do not specify this parameter when SERVICE_MANAGED permissions are used. Otherwise, error code 400 is returned.
  --managed_operation.enable_parallel_operation
    optional    boolean    body    This parameter indicates whether the stack set can create multiple stack set operations concurrently. As an attribute of the stack set, this parameter can be specified by using CreateStackSet API and updated by using UpdateStackSet API.
    
    When false (default), the stack set performs one operation at a time in request order. To be specific, at a time, only one stack set operation in QUEUE_IN_PROGRESS or OPERATION_IN_PROGRESS status can be processed.
    
    When true, the stack set can create operations concurrently, handle non-conflicting operations, and queue conflicting operations. When the conflicting operation is completed, the stack set continues to perform queuing operations in the order of requests. Currently, a maximum of 10 concurrent stack set operations are allowed to be created under the same stack set.
    
    Note: When the stack set allows multiple operations to be created at the same time, if more than one operation deploys same stack instances, these operations are called conflicting operations.
    
    When the stack set is in OPERATION_IN_PROGRESS status, this parameter is not allowed to be modified by UpdateStackSet API.
    
    *Currently, a maximum of 10 stack set operations in QUEUE_IN_PROGRESS or OPERATION_IN_PROGRESS status can exist in one stack set.*
  --stack_set_description
    optional    string    body    Description of a stack set. It can be used by customers to identify their own stack sets.
  --stack_set_id
    optional    string    body    Unique ID of a stack set.
    
    It is a UUID generated by RFS when a stack is created.
    
    Stack set names are unique only at one specific time, so you can create a stack set named HelloWorld and another stack set with the same name after deleting the first one.
    
    For parallel development in a team, users may want to ensure that the stack set they operate is the one created by themselves, not the one with the same name created by other teammates after deleting the previous one. Therefore, they can use this ID for strong matching.
    
    RFS ensures that the ID of each stack set is different and does not change with updates. If the stack_set_id value is different from the current stack set ID, 400 is returned.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOS UpdateStackSet --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOS UpdateStackSet --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "administration_agency_name": "string",
    "administration_agency_urn": "string",
    "call_identity": "SELF",
    "initial_stack_description": "string",
    "managed_agency_name": "string",
    "managed_operation": {
      "enable_parallel_operation": true
    },
    "stack_set_description": "string",
    "stack_set_id": "string"
  },
  "path": {
    "stack_set_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOS UpdateStackSet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 409)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 429)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
