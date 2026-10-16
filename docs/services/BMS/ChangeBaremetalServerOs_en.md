# ChangeBaremetalServerOs

This API is used to change the BMS OS. Password and key pair injection are supported during OS change.

- Service: BMS (BMS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/baremetalservers/{{server_id}}/changeos`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the BMS ID.
  --os-change.imageid
    required    string    body    Specifies the image ID.You can obtain the image ID from the IMS console or by following the instructions in "Querying Images" in Image Management Service API Reference.When using the API for querying images, you can add field ?virtual_env_type=Ironic to filter BMS images.
  --os-change.adminpass
    optional    string    body    Specifies the initial login password of the BMS administrator account. The Linux administrator is root, and the Windows administrator is Administrator. Recommended password complexity requirements are as follows:The password contains 8 to 26 characters.Contains at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters !@$%^-_=+[{}]:,./?The password cannot contain the username or the username in reverse. For Windows BMSs, the password cannot contain more than two consecutive characters in the username.For Linux BMSs, user_data can be used to inject a password. In this case, adminpass is invalid.Either adminpass or keyname can be set.If both adminpass and keyname are empty, user_data in metadata must be set.
  --os-change.keyname
    optional    string    body    Specifies the key pair name.You can create a key pair using the 6.10.3-Creating or Importing an SSH Key Pair (Native OpenStack API) API, or query existing key pairs using the 6.10.1-Querying SSH Key Pairs (Native OpenStack API) API.
  --os-change.metadata.__system__cmkid
    optional    string    body    Specifies the CMK ID, which indicates encryption in metadata. This parameter is used with __system__encrypted.
    
    NOTE:
    
    - For details about how to obtain the CMK ID, [see Querying the List of CMKs](https://support.huaweicloud.com/intl/en-us/api-dew/ListKeys.html).
  --os-change.metadata.__system__encrypted
    optional    string    body    Specifies encryption in metadata. The value can be 0 (encryption disabled) or 1 (encryption enabled).
    
    If this parameter does not exist, the disk will not be encrypted by default.
  --os-change.metadata.user_data
    optional    string    body    Specifies the Linux image root password injected during the BMS OS reinstallation. It is a user-defined initial password.Note: The password change script must be encoded using Base64.Recommended password complexity requirements are as follows:Contains 8 to 26 characters.Contains at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters !@$%^-_=+[{}]:,./?
  --os-change.userid
    optional    string    body    Specifies the user ID. You can obtain the user ID from My Credential on the management console.
```

## Examples

1. Run `hcloud BMS ChangeBaremetalServerOs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BMS ChangeBaremetalServerOs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "os-change": {
      "adminpass": "value",
      "imageid": "value",
      "keyname": "value",
      "metadata": {
        "__system__cmkid": "value",
        "__system__encrypted": "value",
        "user_data": "value"
      },
      "userid": "value"
    }
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

```bash
hcloud BMS ChangeBaremetalServerOs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  jobId
    string    Task ID returned after a task is submitted successfully. You can use this ID to query the task execution status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobId": "9288ec8d769dbc9b01769dc8f261002f"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
