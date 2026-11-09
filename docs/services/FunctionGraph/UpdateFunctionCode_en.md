# UpdateFunctionCode

This API is used to modify the code of a function.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/fgs/functions/{{function_urn}}/code`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --function_urn
    required    string    path    Function URN. For details, see the function model description.
  --code_type
    required    string    body    Function code type. Options:
    - inline: inline code.
    - zip: ZIP file.
    - obs: function code stored in an OBS bucket.
    - jar: JAR file, for Java functions.
    - Custom-Image-Swr: The function code comes from the SWR custom image.
  --code_encrypt_kms_key_id
    optional    string    body    KMS master key ID used for user code encryption.
  --code_filename
    optional    string    body    Name of a function file. This parameter is mandatory only when CodeType is set to jar or zip.
  --code_url
    optional    string    body    If CodeType is set to obs, enter the OBS URL of the function code package. If CodeType is not set to obs, leave this parameter blank.
  --depend_version_list.[N]
    optional    array<string>    body    Dependency version ID list.
  --func_code.file
    optional    string    body    Function code. if not empty the code must be encoded using Base64, when empty use default code.
  --func_code.link
    optional    string    body    Function code URL.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FunctionGraph UpdateFunctionCode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph UpdateFunctionCode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "code_encrypt_kms_key_id": "string",
    "code_filename": "string",
    "code_type": "inline",
    "code_url": "string",
    "depend_version_list": [
      {}
    ],
    "func_code": {
      "file": "string",
      "link": "string"
    }
  },
  "path": {
    "function_urn": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud FunctionGraph UpdateFunctionCode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  func_urn
    string    Function URN.
  func_name
    string    Function name.
  domain_id
    string    Domain ID.
  runtime
    string    Environment for executing a function. Options:
    - Java8
    - Java11
    - Java17
    - Python2.7
    - Python3.6
    - Python3.9
    - Python3.10
    - Go1.8
    - Go1.x
    - Node.js6.10
    - Node.js8.10
    - Node.js10.16
    - Node.js12.13
    - Node.js14.18
    - Node.js16.17
    - Node.js18.15
    - C#(.NET Core 2.0)
    - C#(.NET Core 2.1)
    - C#(.NET Core 3.1)
    - C#(.NET Core 6.0)
    - Custom
    - PHP7.3
    - PHP8.3
    - Cangjie1.0
    - http
    - Custom Image
  code_type
    string    Function code type. Options:
    - inline: inline code.
    - zip: ZIP file.
    - obs: function code stored in an OBS bucket.
    - jar: JAR file, for Java functions.
    - Custom-Image-Swr: The function code comes from the SWR custom image.
  code_url
    string    If CodeType is set to obs, enter the OBS URL of the function code package. If CodeType is not set to obs, leave this parameter blank.
  code_filename
    string    Name of a function file. This parameter is mandatory only when CodeType is set to jar or zip.
  code_size
    integer    Code size in bytes.
  digest
    string    SHA512 hash value of function code, which is used to determine whether the function has changed.
  last_modified
    string    Time when the function was last updated.
  func_code.file
    string    Function code. if not empty the code must be encoded using Base64, when empty use default code.
  func_code.link
    string    Function code URL.
  depend_list.[N]
    array<string>    Dependency ID list.
  depend_version_list.[N]
    array<string>    Dependency version ID list.
  strategy_config.concurrency
    integer    Maximum number of instances for a single function. For v1, the value can be 0 or –1; for v2, it ranges from –1 to 1000.
  strategy_config.concurrent_num
    integer    Number of concurrent requests per instance. This parameter is supported only by v2. The value ranges from 1 to 1,000.
  dependencies.[N].id
    string    Dependency version ID.
  dependencies.[N].owner
    string    Domain ID of the dependency owner.
  dependencies.[N].link
    string    URL of the dependency on OBS.
  dependencies.[N].runtime
    string    Environment for executing a function. Options:
    - Java8
    - Java11
    - Java17
    - Python2.7
    - Python3.6
    - Python3.9
    - Python3.10
    - Go1.8
    - Go1.x
    - Node.js6.10
    - Node.js8.10
    - Node.js10.16
    - Node.js12.13
    - Node.js14.18
    - Node.js16.17
    - Node.js18.15
    - C#(.NET Core 2.0)
    - C#(.NET Core 2.1)
    - C#(.NET Core 3.1)
    - C#(.NET Core 6.0)
    - Custom
    - PHP7.3
    - PHP8.3
    - Cangjie1.0
    - http
    - Custom Image
  dependencies.[N].etag
    string    MD5 value of a dependency.
  dependencies.[N].size
    integer    Dependency size.
  dependencies.[N].name
    string    Dependence name.
  dependencies.[N].description
    string    Dependency description.
  dependencies.[N].file_name
    string    File name of a dependency package (ZIP).
  dependencies.[N].version
    integer    Dependency version ID.
  dependencies.[N].dep_id
    string    Dependency ID.
  dependencies.[N].last_modified
    integer    Time when the function was last updated.
  code_encrypt_kms_key_id
    string    KMS master key ID used for user code encryption.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code_filename": "index.js",
  "code_size": 245,
  "code_type": "inline",
  "digest": "39d51ae334ffb239037e194159f4cc9cec31086719aa73db7d0a608343121a290f7115693e008bd01cb12b99a803856e83aa96173b26c528c41cfed18267e08f",
  "domain_id": "14ee2e3501124efcbca7998baa24xxxx",
  "func_code": {
    "file": "aW1wb3J0IGpzb24KZGVmIGhhbmRsZXIoZXZlbnQsIGNvbnRleHQpOgogICAgb3V0cHV0ID0gJ0hlbGxvIE1zZyBmb3IgbW9kaWZ5OiAnICsganNvbi5kdW1wcyhldmVudCkKICAgIGFrID0gY29udGV4dC5nZXRBY2Nlc3NLZXkoKQogICAgc2sgPSBjb250ZXh0LmdldFNlY3JldEtleSgpCiAgICB0b2tlbiA9IGNvbnRleHQuZ2V0VG9rZW4oKQogICAgcHJpbnQgJ2FrOicgKyBhawogICAgcHJpbnQgJ3NrOicgKyBzawogICAgcHJpbnQgJ3Rva2VuOicgKyB0b2tlbgogICAgcmV0dXJuIG91dHB1dAo+C0NLTqLwKImNCTgBMSn5SC+UbkysuKp1Bj7JQqxds+5p7La/ew4RBTp8IusZ/k2qmqvCDdoBY0ywYCl+RgctnLbTS6hLLj9sNyKoVXiXb1BLAQIeAwoAAAAIAAhYOU8ssPQsgwAAALYAAAAIAAAAAAAAAAAAAADzAgAAAABpbmRleC5weVBLBQYAAAAAAQABADYAAACpAAAAAAA=",
    "link": ""
  },
  "func_name": "test",
  "func_urn": "urn:fss:xxxxxxxxxxxx:7aad83af3e8d42e99ac194e8419e2c9b:function:default:test:latest",
  "last_modified": "2019-09-25T19:02:17+08:00",
  "runtime": "Node.js6.10",
  "strategy_config": {
    "concurrency": -1
  }
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "FSS.1052",
  "error_msg": "Not found the function version"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
