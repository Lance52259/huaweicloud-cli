# CreateStack

CreateStack creates a stack.

* If template, vars, and other information are not included in the request, an empty stack will be created and stack_id will be returned.
* If template, vars, and other information are included in the request, a stack will be created and stack_id and deployment_id will be returned.

- Service: AOS (AOS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/stacks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Client-Request-Id
    required    string    header    A unique request ID is specified by a user to locate a request. UUID is recommended.
  --stack_name
    required    string    body    A stack name is unique within its domain (domain_id), region, and project (project_id). It is case-sensitive and starts with a letter. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --agencies.[N].agency_name
    optional    string    body    IAM agency used by the corresponding provider. RFS uses this agency to access and create resources of the provider. Either agency_name or agency_urn must be specified.
  --agencies.[N].agency_urn
    optional    string    body    Agency URN
    When a user defines an agency, either agency_name or agency_urn must be specified.
    You are advised to set agency_urn when using the trust agency.
  --agencies.[N].provider_name
    optional    string    body    Name of the provider used by a user. If the provider_name value given by the user is duplicate, 400 is returned.
  --description
    optional    string    body    Description of a stack. It can be used by customers to identify their own stacks.
  --enable_auto_rollback
    optional    boolean    body    Auto-rollback flag. If this variable is not assigned, the default value is false, indicating that auto-rollback is disabled by default. (After auto-rollback is enabled, if the deployment fails, the stack is automatically rolled back and returns to the previous stable status.)
    
    In the UpdateStack API, if this variable is not assigned in the RequestBody, the auto-rollback attribute of the stack will not be updated.
    This property is mutually exclusive with the import resources using templates feature, which does not allow the deployment of templates containing imported resources if the stack's auto-rollback is set to true.
  --enable_deletion_protection
    optional    boolean    body    Deletion protection flag. If this variable is not assigned, the default value is false, indicating that deletion protection is disabled by default. (After deletion protection is enabled, stacks cannot be deleted.)
    
    In the UpdateStack API, if this variable is not assigned in the RequestBody, the deletion protection attribute of the stack will not be updated.
  --template_body
    optional    string    body    HCL template, which describes the target status of a resource. RFS compares the difference between the statuses of this template and the current remote resource.
    
    You can specify either template_body or template_uri, not both.
    
    **Note**:
      * Stack sets do not encrypt sensitive data. RFS uses, logs, displays, and stores template_body as plaintext.
  --template_uri
    optional    string    body    OBS address of an HCL template. The template describes the target status of a resource. RFS compares the difference between the statuses of this template and the current remote resource.
    
    Ensure that the OBS address is located in the same region as the RFS.
    
    The corresponding file must be a tf file or a zip package.
    
    A .tf file must be named with a .tf or .tf.json suffix, compatible with HCL, and UTF-8 encoded.
    
    Currently, only the .zip package is supported. The file name extension must be .zip. The decompressed files cannot contain .tfvars files. The maximum size of the file is 1 MB before decompression and 1 MB after decompression. A maximum of 100 files can be archived to one .zip package.
    
    You can specify either template_body or template_uri, not both.
    
    **Note**:
    * Stack sets do not encrypt sensitive data. RFS uses, logs, displays, and stores the template file content corresponding to template_uri as plaintext.
      * If the template file specified by the template_uri is in .zip format, the names of the files or folders within the package contain a maximum of 255 bytes, the length of the longest directory cannot exceed 2048 bytes, and the size of the .zip package cannot exceed 1 MB.
  --vars_body
    optional    string    body    Content of the HCL variable file. Transferring parameters is supported by the HCL template. The same template can use different parameters for different purposes.
    
    * The vars_body uses the tfvars format of HCL. You can submit the content in the .tfvars file to the vars_body.
    
    * RFS supports vars_structure, vars_body, and vars_uri. If they declare the same variable, error 400 will be reported.
    
    * If vars_body is too large, you can use vars_uri.
    
    * Stack sets do not encrypt sensitive data. RFS uses, logs, displays, and stores vars_body as plaintext.
  --vars_structure.[N].encryption.kms.cipher_text
    optional    string    body    Ciphertext of data encryption key.
  --vars_structure.[N].encryption.kms.id
    optional    string    body    KMS key ID is used by RFS during decryption. Generally, the key ID is that used for encryption.
  --vars_structure.[N].var_key
    optional    string    body    Variable name.
  --vars_structure.[N].var_value
    optional    string    body    Variable value.
    
    Variables must be in the form of a string. If a parameter is a number, it must also be in the form of a string, for example, '10'.
    
    For different types or complex structures, you can use vars_uri or vars_body.
  --vars_uri
    optional    string    body    OBS address of the HCL parameter file. Transferring parameters is supported by the HCL template. The same template can use different parameters for different purposes.
    
    Ensure that the OBS address is located in the same region as the RFS.
    
    * vars_uri directs to a pre-signed URL of OBS. Currently, other addresses are not supported.
    
    * RFS supports vars_structure, vars_body, and vars_uri. If they declare the same variable, error 400 will be reported.
    
    The content in vars_uri uses the tfvars format of HCL. You can save the content in .tfvars to a file, upload the file to OBS, and transfer the pre-signed URL of OBS to vars_uri.
    
    * Stack sets do not encrypt sensitive data. RFS uses, logs, displays, and stores the variable file content corresponding to vars_uri as plaintext.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOS CreateStack --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOS CreateStack --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agencies": [
      {
        "agency_name": "string",
        "agency_urn": "string",
        "provider_name": "string"
      }
    ],
    "description": "string",
    "enable_auto_rollback": true,
    "enable_deletion_protection": true,
    "stack_name": "string",
    "template_body": "string",
    "template_uri": "string",
    "vars_body": "string",
    "vars_structure": [
      {
        "encryption": {
          "kms": {
            "cipher_text": "string",
            "id": "string"
          }
        },
        "var_key": "string",
        "var_value": "string"
      }
    ],
    "vars_uri": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOS CreateStack --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  stack_id
    string    Unique stack ID.
    
    It is a UUID generated by RFS when a stack is created.
    
    Stack names are unique at one specific time, so you can create a stack named HelloWorld and another stack with the same name after deleting the first one.
    
    For parallel development in a team, users may want to ensure that the stack they operate is the one created by themselves, not the one with the same name created by other teammates after deleting the previous one. Therefore, they can use this ID for strong matching.
    
    RFS ensures that the ID of each stack is different and does not change with updates. If the stack_id value is different from the current stack ID, 400 is returned.
  deployment_id
    string    Deployment ID
    Deployment request is accepted by RFS and will be processed asynchronously. You can call GetStackMetadata to query the stack status.
    
    **Note:**
      * The RFS will persist the deployment request and return the response immediately. Clients do not need to wait for the request to be processed. Therefore, users cannot detect the result in real-time.
      * RFS queues these asynchronous deployment requests and processes them in order. The maximum waiting time for each deployment is 6 hours.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "stack_id": "ea6a4f0e-ee8a-494e-b12a-8be4a1e65af2"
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
