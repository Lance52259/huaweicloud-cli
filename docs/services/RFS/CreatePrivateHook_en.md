# CreatePrivateHook

CreatePrivateHook

Create a private hook with an initial default version. When creating a private hook, you need to create an initial default version at the same time. An empty private hook cannot be created.
The private hook takes effect when triggering the stack deployment only after the configuration is set. The stack uses the default version of the private hook. If no configuration is specified when a private hook is created, the private hook does not take effect during stack deployment. You can update the configuration by calling UpdatePrivateHook API.

  * Currently, Stack Service APIs that support hook policy validation are as follows: 
      CreateExecutionPlan
      ApplyExecutionPlan
      CreateStack
      DeployStack
      ContinueDeployStack
      DeleteStack
      DeleteStackEnhanced
  * The version specified when the private hook is created is the initial default version.
  * If a private hook with the same name already exists in the current domain_id + region, 409 is returned.
  * We recommend users to use a three-part namespace for naming the private hook: {custom-hook-name}-{hook application context}-hook.
  * The version must follow the Semantic Version and is customized by the user.
  * RFS performs validations on private hooks, such as file size checks and policy document syntax validation. If any errors are found, the creation of the hook will fail.
  * Currently, our system exclusively facilitates pre-deployment validation for stacks; in-stack deployment checks are not yet supported. If the pre-deployment validation is passed, the deployment is continued. Otherwise, the deployment stops and stack events are recorded.
  * Only support policy templates written in Rego (https://www.openpolicyagent.org/docs/latest/policy-language/) and identified by the OPA open source engine. (Users can use policy_uri or policy_body to specify the policy file content.)
  * Use hook_result of the object type as the decision result. The name of the package where the hook_result is located must be policy. The format of hook_result is as follows:
      ```
      hook_result := {
        "is_passed": Bool,
        "err_msg": String,
      }
      ```
    is_passed is mandatory and err_msg is optional. RFS queries the policy.hook_result[is_passed] to determine whether the policy verification is passed.
    * If the value of policy.hook_result[is_passed] is true, the policy passes the verification and RFS will continue to deploy stacks.
    * If the value of policy.hook_result[is_passed] is false, the policy fails to be verified. In this case, RFS stops deploying stacks and records the stack event information. The information content is policy.hook_result[err_msg]. If err_msg is not set, the stack event information is the default error information (Validate private hook failed).
    * If policy.hook_result is not used, the policy does not take effect and the RFS continues to deploy stacks.
  * The policy template does not support data obtaining by invoking APIs of other services, network access in any form, user-defined functions or methods in any form, local file reading, or system operations.

The policy template syntax for a private hook is as follows:
```
package policy

import rego.v1

hook_result := {
  "is_passed": input.message == "world",
  "err_msg": "The error msg when private hook is not passed the validation",
}
```

- Service: RFS (RFS)
- API Version: v1
- Request: `POST /v1/private-hooks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --Client-Request-Id
    required    string    header    Unique request ID. It is specified by a user and is used to locate a request. UUID is recommended.
  --hook_name
    required    string    body    Private hook name. The name is unique within its domain (domain_id) and region. It can contain Chinese characters, uppercase and lowercase letters, digits, underscores (_), and hyphens (-). The first character must be a Chinese or English character. It is case sensitive.
  --hook_version
    required    string    body    Private hook version. The version number follows the Semantic Version and is customized by the user.
  --configuration.failure_mode
    optional    string    body    Specifies the behavior when the private hook validation fails. Valid values are FAIL or WARN. The default value is WARN.
    
    FAIL: Specifies that if this private hook validation fails, the stack will stop deploying, and the stack status will be updated to DEPLOYMENT_FAILED.
    WARN: Specifies that if this private hook validation fails, only a warning message will be displayed through the stack events, but it will not affect the deployment of the stack.
  --configuration.target_stacks
    optional    string    body    Specifies the target stack where the private hook takes effect. The value can be NONE or ALL. The default value is NONE.
    
    NONE: Specifies that this private hook will not be applied to any stacks.
    ALL: Specifies that the private hook will be applied to all stacks under the account.
  --hook_description
    optional    string    body    Description of a private hook. It can be used by customers to identify their own private hooks. You can update the description of the private hook by calling UpdatePrivateHook API.
  --hook_version_description
    optional    string    body    Description of the private hook version. It can be used by users to identify and manage private hook versions. Note: The private hook version is immutable, so the description cannot be updated. If it needs to be updated, please delete private hook version and rebuild it.
  --policy_body
    optional    string    body    Policy content. The content must be written in the Rego language, which is recognizable by the open-source OPA (Open Policy Agent) engine, as described in the documentation at https://www.openpolicyagent.org/docs/latest/policy-language/.
    
    Either policy_uri or policy_body must be specified.
  --policy_uri
    optional    string    body    OBS address of the policy file. The content must be written in the Rego language, which is recognizable by the open-source OPA (Open Policy Agent) engine, as described in the documentation at https://www.openpolicyagent.org/docs/latest/policy-language/.
    
    Ensure that the OBS address is located in the same region as the RFS.
    
    The policy file can be a single file or a .zip package. A single file must end with .rego. A .zip package must end with .zip.
    
    The policy file verification requirements are as follows:
      * Files must be UTF8 encoded
      * During creation, validations are performed for size, format, syntax, etc.
      * The policy file must be in UTF-8 encoding format.
      * The size of a single file or compressed package before and after decompression must be less than 1 MB.
      * The number of files in the compressed package cannot exceed 100.
      * The maximum length of file paths in the compressed package is 2048 characters.
      * The maximum length of the policy file name in the compressed package is 255 bytes.
    
    Either policy_uri or policy_body must be specified.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RFS CreatePrivateHook --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RFS CreatePrivateHook --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "configuration": {
      "failure_mode": "WARN",
      "target_stacks": "NONE"
    },
    "hook_description": "string",
    "hook_name": "string",
    "hook_version": "string",
    "hook_version_description": "string",
    "policy_body": "string",
    "policy_uri": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RFS CreatePrivateHook --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  hook_id
    string    Unique ID of a private hook.
    
    It is an UUID generated by RFS when a private hook is created.
    
    Private hook names are unique only at one specific time, so you can create a private hook named helloWorld and another private hook with the same name after deleting the first one.
    
    For parallel development in a team, users may want to ensure that the private hook they operate is the one created by themselves, not the one with the same name created by other teammates after deleting the previous one. Therefore, they can use this ID for strong matching.
    
    RFS ensures that the ID of each private hook is different and does not change with updates. If the hook_id value is different from the current private hook ID, error code 400 is returned.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "hook_id": "1b15e005-bdbb-4bd7-8f9a-a09b6774b4b3"
}
```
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
