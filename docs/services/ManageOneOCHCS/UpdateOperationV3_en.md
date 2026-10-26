# UpdateOperationV3

API for updating operation V3.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `PUT /rest/moautoops/v3/operations/{{operationId}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --operationId
    required    string    path    Indicates the operation ID.
  --certsn
    required    string    query    serial number of the certificate, upload the certificate on the System-System Integration-Trust Certificates of the OM plane, it will be used to set up an HTTPS connection for callback and encrypts the noise value to the user.
  --noise
    required    string    query    encrypted ciphertext, used to verify callback requests.
  --timestamp
    required    integer    query    time to send operation request, millisecond-level timestamp.
  --verifyUrl
    required    string    query    callback server address created by user, used to verify script content, use HTTPS protocol, the SHA256 value calculated from the script content is used as the path parameter and placed at the end.
  --cloudService
    optional    string    body    cloud service.
  --cloudServiceVersion
    optional    string    body    cloud service version.
  --description
    optional    string    body    description of the operation.
  --execEnv
    optional    string    body    Script Execution Environment. The value can be:
    * remote  (remote Operations)
    * local (local Operations)
  --execution.content
    optional    string    body    Indicates the script content.
  --execution.language
    optional    string    body    Indicates the script language. The value can be:
    * python
    * shell
    * bat
  --execution.runner
    optional    string    body    the user executing the operation.
  --execution.scriptId
    optional    string    body    origin ID of the script in the user system, used to send to callback sever for script validation.
  --execution.timeoutSeconds
    optional    integer    body    the timeout for executing the script (in seconds).
  --inputs.[N].defaultValue
    optional    string    body    Indicates the default parameter.
  --inputs.[N].description
    optional    string    body    Indicates the parameter description.
  --inputs.[N].descriptionEnUs
    optional    string    body    Indicates the parameter description in English.
  --inputs.[N].encrypted
    optional    boolean    body    Indicates whether to encrypt the parameter.
  --inputs.[N].id
    optional    integer    body    Indicates the input parameter ID(only used to query, don't add this param when creating or updating operation params).
  --inputs.[N].name
    optional    string    body    Indicates the parameter name.
  --inputs.[N].nameTip
    optional    string    body    Indicates the tip of the parameter name.
  --inputs.[N].nameTipEnUs
    optional    string    body    Indicates the tip of the parameter name in English.
  --inputs.[N].paramExtValues.[N].{*}
    optional    string    body    Parameter extension information. File parameters include the file name, ID and server ID. Enumerated parameters include the ID, enumerated name, enumerated English name, enumerated ID(only used to query, don't add this param when creating or updating operation params).
  --inputs.[N].paramSeq
    optional    integer    body    Indicates the input parameter sequence ID(only used to query, don't add this param when creating or updating operation params).
  --inputs.[N].paramType
    optional    string    body    Indicates the parameter type. The value can be:
    * text(text type)
    * date(date type)
    * enum(enum type, only used to query, not support create/update)
    * file(file type, only used to query, not support create/update)
  --inputs.[N].required
    optional    boolean    body    Indicates whether the parameter is mandatory.
  --inputs.[N].validateRule
    optional    string    body    Indicates the verification rule(Only applicable to text parameters).
  --name
    optional    string    body    Indicates the operation name.
  --outputs.[N].description
    optional    string    body    Indicates the parameter description.
  --outputs.[N].descriptionEnUs
    optional    string    body    Indicates the parameter description in English.
  --outputs.[N].encrypted
    optional    boolean    body    Indicates whether to encrypt the parameter.
  --outputs.[N].id
    optional    integer    body    Indicates the output parameter ID of the operation.
  --outputs.[N].name
    optional    string    body    Indicates the parameter name.
  --outputs.[N].paramType
    optional    string    body    Indicates the parameter type. The value can be:
    * text  (text type)
    * file(file type)
    * date(date type)
  --packageName
    optional    string    body    Indicates the package name.
  --packageVersion
    optional    string    body    Indicates the package version.
  --resourceLimit.limits.[N].limitResourceType
    optional    string    body    Indicates the resource type.The value can be:
    * cpu (CPU)
    * memory (memory)
    * subProcess (subProcess)
    * stackSize (stack size)
    * fileHandler (file handler)
    * diskReadRate (disk read rate)
    * diskWriteRate (disk write rate)
  --resourceLimit.limits.[N].limitType
    optional    string    body    Indicates the resource limit type.The value can be:
    * absolute (absolute limit)
    * unlimited (not limit)
    * relative (relative limit)
  --resourceLimit.limits.[N].value
    optional    string    body    limit value.
  --resourceLimit.policy
    optional    string    body    Indicates the resource limit policy.The value can be:
    * default (system default limit)
    * unlimited (not limit)
    * custom (custom limit)
  --status
    optional    string    body    Indicates the status.The value can be:
    * published (Published)
    * unpublished (Unpublished)
  --version
    optional    integer    body    operation version.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS UpdateOperationV3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS UpdateOperationV3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cloudService": "value",
    "cloudServiceVersion": "value",
    "description": "value",
    "execEnv": "value",
    "execution": {
      "content": "value",
      "language": "value",
      "runner": "value",
      "scriptId": "value",
      "timeoutSeconds": 1
    },
    "inputs": [
      {
        "defaultValue": "value",
        "description": "value",
        "descriptionEnUs": "value",
        "encrypted": true,
        "id": 1,
        "name": "value",
        "nameTip": "value",
        "nameTipEnUs": "value",
        "paramExtValues": [
          {
            "{*}": "value"
          }
        ],
        "paramSeq": 1,
        "paramType": "value",
        "required": true,
        "validateRule": "value"
      }
    ],
    "name": "value",
    "outputs": [
      {
        "description": "value",
        "descriptionEnUs": "value",
        "encrypted": true,
        "id": 1,
        "name": "value",
        "paramType": "value"
      }
    ],
    "packageName": "value",
    "packageVersion": "value",
    "resourceLimit": {
      "limits": [
        {
          "limitResourceType": "value",
          "limitType": "value",
          "value": "value"
        }
      ],
      "policy": "value"
    },
    "status": "value",
    "version": 1
  },
  "path": {
    "operationId": "value"
  },
  "query": {
    "certsn": "value",
    "noise": "value",
    "timestamp": 1,
    "verifyUrl": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS UpdateOperationV3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "0",
  "message": null,
  "success": true
}
```

## Common Error Codes

No built-in error code data for this service.
