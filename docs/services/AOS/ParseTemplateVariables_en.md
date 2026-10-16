# ParseTemplateVariables

ParseTemplateVariables

This API parses variables in your input template and returns all variable blocks in the template.

* If variables are defined in the input template, 200 and all variables are returned.
* If variables are not defined in the input template, 200 and an empty object are returned.
* If your request or the input template is invalid, 400 is returned.

- Service: AOS (AOS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/template-analyses/variables`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Client-Request-Id
    required    string    header    A unique request ID is specified by a user to locate a request. UUID is recommended.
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
```

## Examples

```bash
hcloud AOS ParseTemplateVariables --cli-profile=profileName --project_id=value --Client-Request-Id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  variables.[N].name
    string    Variable name.
    
    For example, in the following HCL template, the value of name is my_hello_world_variable.
    
    ```hcl
    variable "my_hello_world_variable" {
      type = string
      description = "this is a variable"
      default = "hello world"
      sensitive = false
      nullable = false
      validation {
        condition     = length(var.my_hello_world_variable) > 0 && substr(var.my_hello_world_variable, 0, 5) == "hello"
        error_message = "my_hello_world_variable should start with 'hello'."
      }
    }
    ```
    
    In a JSON template, the value of name is my_hello_world_variable.
    
    ```json
    {
      "variable": {
        "my_hello_world_variable": [
          {
            "default": "hello world",
            "description": "this is a variable",
            "nullable": false,
            "sensitive": false,
            "type": "string",
            "validation": [
              {
                "condition": "${length(var.my_hello_world_variable) > 0 && substr(var.my_hello_world_variable, 0, 5) == \"hello\"}",
                "error_message": "my_hello_world_variable should start with 'hello'."
              }
            ]
          }
        ]
      }
    }
    ```
  variables.[N].type
    string    Variable type.
    
    For example, in the following HCL template, the value of type is string.
    
    ```hcl
    variable "my_hello_world_variable" {
      type = string
      description = "this is a variable"
      default = "hello world"
      sensitive = false
      nullable = false
      validation {
        condition     = length(var.my_hello_world_variable) > 0 && substr(var.my_hello_world_variable, 0, 5) == "hello"
        error_message = "my_hello_world_variable should start with 'hello'."
      }
    }
    ```
    
    In a JSON template, the value of type is string.
    
    ```json
    {
      "variable": {
        "my_hello_world_variable": [
          {
            "default": "hello world",
            "description": "this is a variable",
            "nullable": false,
            "sensitive": false,
            "type": "string",
            "validation": [
              {
                "condition": "${length(var.my_hello_world_variable) > 0 && substr(var.my_hello_world_variable, 0, 5) == \"hello\"}",
                "error_message": "my_hello_world_variable should start with 'hello'."
              }
            ]
          }
        ]
      }
    }
    ```
  variables.[N].description
    string    Variable description.
    
    For example, in the following HCL template, the value of description is `this is a variable`.
    
    ```hcl
    variable "my_hello_world_variable" {
      type = string
      description = "this is a variable"
      default = "hello world"
      sensitive = false
      nullable = false
      validation {
        condition     = length(var.my_hello_world_variable) > 0 && substr(var.my_hello_world_variable, 0, 5) == "hello"
        error_message = "my_hello_world_variable should start with 'hello'."
      }
    }
    ```
    
    In a JSON template, the value of description is `this is a variable`.
    
    ```json
    {
      "variable": {
        "my_hello_world_variable": [
          {
            "default": "hello world",
            "description": "this is a variable",
            "nullable": false,
            "sensitive": false,
            "type": "string",
            "validation": [
              {
                "condition": "${length(var.my_hello_world_variable) > 0 && substr(var.my_hello_world_variable, 0, 5) == \"hello\"}",
                "error_message": "my_hello_world_variable should start with 'hello'."
              }
            ]
          }
        ]
      }
    }
    ```
  variables.[N].default
    object    Default variable value. The type of the return value is the same as that defined in the type field.
    
    For example, for a variable whose type is string, the type of the return value is string; for a variable whose type is number, the type of the return value is number.
    
    For example, in the following HCL template, the value of default is `hello world`.
    
    ```hcl
    variable "my_hello_world_variable" {
      type = string
      description = "this is a variable"
      default = "hello world"
      sensitive = false
      nullable = false
      validation {
        condition     = length(var.my_hello_world_variable) > 0 && substr(var.my_hello_world_variable, 0, 5) == "hello"
        error_message = "my_hello_world_variable should start with 'hello'."
      }
    }
    ```
    
    In a JSON template, the value of default is `hello world`.
    
    ```json
    {
      "variable": {
        "my_hello_world_variable": [
          {
            "default": "hello world",
            "description": "this is a variable",
            "nullable": false,
            "sensitive": false,
            "type": "string",
            "validation": [
              {
                "condition": "${length(var.my_hello_world_variable) > 0 && substr(var.my_hello_world_variable, 0, 5) == \"hello\"}",
                "error_message": "my_hello_world_variable should start with 'hello'."
              }
            ]
          }
        ]
      }
    }
    ```
  variables.[N].sensitive
    boolean    Whether the variable is sensitive.
    
    If sensitive is not defined in the variable, false is returned by default.
    
    For example, in the following HCL template, the value of sensitive is false.
    
    ```hcl
    variable "my_hello_world_variable" {
      type = string
      description = "this is a variable"
      default = "hello world"
      sensitive = false
      nullable = false
      validation {
        condition     = length(var.my_hello_world_variable) > 0 && substr(var.my_hello_world_variable, 0, 5) == "hello"
        error_message = "my_hello_world_variable should start with 'hello'."
      }
    }
    ```
    
    In a JSON template, the value of sensitive is false.
    
    ```json
    {
      "variable": {
        "my_hello_world_variable": [
          {
            "default": "hello world",
            "description": "this is a variable",
            "nullable": false,
            "sensitive": false,
            "type": "string",
            "validation": [
              {
                "condition": "${length(var.my_hello_world_variable) > 0 && substr(var.my_hello_world_variable, 0, 5) == \"hello\"}",
                "error_message": "my_hello_world_variable should start with 'hello'."
              }
            ]
          }
        ]
      }
    }
    ```
  variables.[N].nullable
    boolean    Whether the variable can be set to null.
    
    If nullable is not defined in the variable, true is returned by default.
    
    For example, in the following HCL template, the value of nullable is false.
    
    ```hcl
    variable "my_hello_world_variable" {
      type = string
      description = "this is a variable"
      default = "hello world"
      sensitive = false
      nullable = false
      validation {
        condition     = length(var.my_hello_world_variable) > 0 && substr(var.my_hello_world_variable, 0, 5) == "hello"
        error_message = "my_hello_world_variable should start with 'hello'."
      }
    }
    ```
    
    In a JSON template, the value of nullable is false.
    
    ```json
    {
      "variable": {
        "my_hello_world_variable": [
          {
            "default": "hello world",
            "description": "this is a variable",
            "nullable": false,
            "sensitive": false,
            "type": "string",
            "validation": [
              {
                "condition": "${length(var.my_hello_world_variable) > 0 && substr(var.my_hello_world_variable, 0, 5) == \"hello\"}",
                "error_message": "my_hello_world_variable should start with 'hello'."
              }
            ]
          }
        ]
      }
    }
    ```
  variables.[N].validations.[N].condition
    string    Variable expression.
  variables.[N].validations.[N].error_message
    string    Error message generated upon verification failure.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "variables": [
    {
      "default": "my_default_vpc",
      "name": "name",
      "nullable": true,
      "sensitive": true,
      "type": "string",
      "validations": [
        {
          "condition": "${length(var.id) \u003e 2 \u0026\u0026 substr(var.id, 0, 2) == \"my\"}",
          "error_message": "The id value must be a valid id, starting with my."
        }
      ]
    }
  ]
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
