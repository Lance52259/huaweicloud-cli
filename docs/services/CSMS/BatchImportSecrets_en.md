# BatchImportSecrets

Import secrets in batches.

- Service: CSMS (CSMS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/secrets/batch-import`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --secrets.[N].name
    required    string    body    Name of the credential to be created.
    Constraint: The value can contain 1 to 64 characters and must match the regular expression: ^[a-zA-Z0-9._-]{1,64}$
  --secrets.[N].auto_rotation
    optional    boolean    body    Automatic rotation
    The value can be true (enabled) or false (disabled). The default value is false.
  --secrets.[N].description
    optional    string    body    Description of a secret.
    Constraint: It can contain up to 2,048 bytes.
  --secrets.[N].enterprise_project_id
    optional    string    body    This parameter is provided for enterprise users. If you are an enterprise user and have created an enterprise project, select the enterprise project to be bound to the key from the drop-down list. The default project is default.
    For users who have not enabled Enterprise Management, the Enterprise Project parameter is not displayed on the page and does not need to be configured.
  --secrets.[N].event_subscriptions.[N]
    optional    array<string>    body    Basic event type
  --secrets.[N].kms_key_id
    optional    string    body    ID of the KMS master key used to encrypt the protection secret value. If you do not specify this parameter, the secret management service uses the default master key named csms/default by default to encrypt the secret value created by your account. If the KMS you specified does not exist under your account, it will be automatically created.
  --secrets.[N].rotation_config
    optional    string    body    Rotation configuration
    Constraints: The value contains a maximum of 1,024 characters.
    This parameter is mandatory when secret_type is RDS-FG or GaussDB-FG. The parameter format is {"InstanceId":"","SecretSubType":""}.
    Description: InstanceId indicates the instance ID, and SecretSubType indicates the rotation subtype. The value can be SingleUser or MultiUser.
    SingleUser: Single-user rotation is used. A new password is created for the account for each rotation.
    MultiUser: Dual-user rotation is used. The users are labeled as SYSCURRENT and SYSPREVIOUS, respectively. During secret rotation, the password of the account who is labeled as SYSPREVIOUS is reset, and a random password is generated. Then, the labels are switched for the users.
  --secrets.[N].rotation_func_urn
    optional    string    body    Specifies the URN of a FunctionGraph function.
  --secrets.[N].rotation_period
    optional    string    body    Rotation period
    Constraints: 6 hours - 8,760 hours (365 days)
    Type: Integer[unit]. Integer indicates the time length. unit indicates the time unit, which can be d (day), h (hour), m (minute), or s (second). For example, 1d indicates one day, and 24h also indicates one day.
    Note: This parameter is mandatory when automatic rotation is enabled.
  --secrets.[N].secret_binary
    optional    string    body    Plaintext of a binary secret encoded using Base64. CSMS encrypts the plaintext and stores it in the initial version of the secret.
    Type: Base64-encoded binary data object
    Constraint: Either **secret_binary** or **secret_string** must be configured. The maximum size is 32 KB.
  --secrets.[N].secret_string
    optional    string    body    Plaintext of a text secret. CSMS encrypts the plaintext and stores it in the initial version of the secret.
    Constraint: Either **secret_binary** or **secret_string** must be configured. The maximum size is 32 KB.
  --secrets.[N].secret_type
    optional    string    body    Secret type.
    - COMMON: Common secret (default) stores sensitive information in the application system.
    - RDS: RDS secrets. RDS secrets are used to store RDS account information.(This value is no longer supported and is replaced by RDS-FG.)
    - RDS-FG：RDS secrets. RDS secrets are used to store RDS account information.
    - GaussDB-FG：TaurusDB secrets. TaurusDB secrets are used to store TaurusDB account information.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSMS BatchImportSecrets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSMS BatchImportSecrets --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "secrets": [
      {
        "auto_rotation": "this is a demo secret auto rotation",
        "description": "this is a demo",
        "enterprise_project_id": "string",
        "event_subscriptions": [
          {}
        ],
        "kms_key_id": "string",
        "name": "demo",
        "rotation_config": "this is a demo secret rotation config",
        "rotation_func_urn": "urn:fss:{region}:46b6f338fc3445b8846c71dfb1fbxxxx:function:default:test2-0:latest",
        "rotation_period": "this is a demo secret rotation period",
        "secret_binary": "this is a demo secret binary",
        "secret_string": "this is a demo secret string",
        "secret_type": "COMMON"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSMS BatchImportSecrets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error_list.[N].name
    string    Name.
  error_list.[N].error_msg
    string    Failure Cause.
  total
    integer    Total Number of Records.
  success
    integer    Number of successful records.
  failed
    integer    Number of failed records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_list": [
    {
      "error_msg": "string",
      "name": "string"
    }
  ],
  "failed": 0,
  "success": 0,
  "total": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
