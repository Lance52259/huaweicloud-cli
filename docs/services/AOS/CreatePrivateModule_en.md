# CreatePrivateModule

Create a Private Module (CreatePrivateModule)

Create a private empty module. If you specify module_version and module_uri, a private module version will be created along with the private module.
  * Modules allow you to bundle reusable code together.
  * If a private module with the same name already exists in the current account, an error message will be returned.
  * Each version number can be defined by following the semantic versioning format.
  * RFS conducts basic validations on modules, including file size, decompression capability, and number of files. However, it does not perform detailed verification, such as syntax checking.

The following example is a HCL-formatted template, which shows how to reference a private module:
```
module "my_hello_word_module" {
  source = "rf://rfs.{region_id}.myhuaweicloud.com/private/{domain_id}/{module_name}?version=={module_version}"
}
```

The following example is a JSON-formatted template, which shows how to reference a private module using the correct syntax:
```
{
  "module": {
    "my_hello_word_module": {
      "source": "rf://rfs.{region_id}.myhuaweicloud.com/private/{domain_id}/{module_name}?version=={module_version}"
    }
  }
}
```
The module URLs (value of the source field) in the previous two examples come from the module_source field, which can be obtained by calling the ShowPrivateModuleVersionMetadata API.

- Service: AOS (AOS)
- API Version: v1
- Request: `POST /v1/private-modules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --Client-Request-Id
    required    string    header    A unique request ID is specified by a user to locate a request. UUID is recommended.
  --module_name
    required    string    body    Name of a private module. The name is unique within its domain (domain_id) and region. Only letters, digits, underscores (_), and hyphens (-) are allowed. It is case-sensitive and must start with a letter.
  --module_description
    optional    string    body    Description of a private module. It serves as an identifier for you to recognize managed private modules. To update the description of a private module, call the UpdatePrivateModuleMetadata API.
  --module_uri
    optional    string    body    Address for accessing the module package in OBS. Modules allow you to bundle reusable code together.
    
    The OBS address can be accessed across regions of the same type. Regions are classified into universal regions and dedicated regions. A universal region provides universal cloud services for common tenants. A dedicated region provides specific services for specific tenants.
    
    The module package must be ZIP-formatted. To ensure the validity of the module package, the module package:
    * Cannot contain files whose names end with ".tfvars" .
    * Cannot exceed 1 MB in size before and after decompression.
    * Cannot contain more than 100 files.
    * Cannot contain file paths starting with a forward slash (/).
    * Disallow spaces (" "), single periods ("."), or double periods ("..") between separators in file paths.
    * Allow each file path to be up to 2048 characters long.
    * Allow each file name to be up to 255 characters long.
    * Must include at least one template file (whose name ends with ".tf" or ".tf.json").
    
    **Notes**:
    * Modules do not support encryption for sensitive data. The module package associated with the module_uri is used, logged, displayed, and stored in plaintext by RFS.
  --module_version
    optional    string    body    Module version number. Each version number can be defined by following the semantic versioning format.
  --version_description
    optional    string    body    Description of a module version. It serves as an identifier for you to recognize and manage module versions. Note: A module version is immutable and cannot have its description updated. You can only delete the current version and create another one with the desired description.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOS CreatePrivateModule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOS CreatePrivateModule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "module_description": "string",
    "module_name": "string",
    "module_uri": "string",
    "module_version": "string",
    "version_description": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOS CreatePrivateModule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  module_id
    string    Unique ID of a private module.
    
    It is a UUID generated by RFS when a module is created.
    
    Private module names are unique only at a specific time, so you can create a private module named HelloWorld and another private module with the same name after deleting the first one.
    
    For parallel development, team members may want to ensure that they are operating the private module they created, not the one with the same name created by other members after deleting the previous one.
    
    To avoid this mismatch, check the ID, since RFS ensures each private module has a unique ID that does not change with updates. If the module_id differs from the current module ID, error code 400 is returned.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "module_id": "fd0e12bc-a1a4-4cac-8cbe-b023c389736b"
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
