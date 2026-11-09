# ReinstallServerWithCloudInit

This API is used to reinstall an ECS OS. During the system disk reinstallation using the original image, the data disks of the ECS remain unchanged.

After this API is called, the system uninstalls the system disk, uses the original image to create a system disk, and attaches it to the ECS. In this way, the OS is reinstalled.

- Service: ECS (ECS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/cloudservers/{{server_id}}/reinstallos`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the ECS ID.
  --os-reinstall.adminpass
    optional    string    body    Specifies the initial password of the ECS administrator.
    
    The Windows administrator username is Administrator, and the Linux administrator username is root.
    
    Password complexity requirements:
    
    8 to 26 characters
    The password must contain at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters (!@$%^-_=+[{}]:,./?~#*).
    NOTE:
    The Windows ECS password cannot contain the username, the username in reverse, or more than two characters in the same sequence as they appear in the username.
    Linux ECSs can use user_data to inject passwords. In such a case, adminpass is unavailable.
    Either adminpass or keyname is set.
    If both adminpass and keyname are empty, user_data in metadata must be set.
  --os-reinstall.keyname
    optional    string    body    Specifies the key pair name.
    
    Keys can be created using the key creating API [Creating and Importing an SSH Key Pair](https://support.huaweicloud.com/intl/en-us/api-ecs/en-us_topic_0020212678.html) or obtained using the SSH key query API [Querying SSH Key Pairs](https://support.huaweicloud.com/intl/en-us/api-ecs/ecs_03_1201.html).
  --os-reinstall.metadata.BYOL
    optional    string    body    If you have an OS or a software license (a license certified based on the number of physical servers and cores), you can migrate your services to the cloud platform using bring your own license (BYOL) model to continue using your existing licenses.
    - true: Use your existing licenses.
    - Other values are invalid and an error will be reported.
  --os-reinstall.metadata.__system__cmkid
    optional    string    body    Specifies the CMK ID, which indicates encryption in metadata. This parameter is used with __system__encrypted.
    
    NOTE:
    
    - For details about how to obtain the CMK ID, [see Querying the List of CMKs](https://support.huaweicloud.com/intl/en-us/api-dew/ListKeys.html).
  --os-reinstall.metadata.__system__encrypted
    optional    string    body    Specifies encryption in metadata. The value can be 0 (encryption disabled) or 1 (encryption enabled).
    
    If this parameter does not exist, the disk will not be encrypted by default.
  --os-reinstall.metadata.user_data
    optional    string    body    Specifies the user data to be injected to the ECS during the creation. Text and text files can be injected.
    
    NOTE:
    The content of user_data must be encoded with base64.
    The maximum size of the content to be injected (before encoding) is 32 KB.
    For more details, see [Injecting User Data into ECSs](https://support.huaweicloud.com/intl/en-us/usermanual-ecs/en-us_topic_0032380449.html).
  --os-reinstall.mode
    optional    string    body    Specifies whether the ECS supports OS reinstallation when the ECS is running.
    
    If the parameter value is withStopServer, the ECS supports OS reinstallation when the ECS is running. In such a case, the system automatically stops the ECS before reinstalling its OS.
  --os-reinstall.userid
    optional    string    body    Specifies the user ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS ReinstallServerWithCloudInit --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS ReinstallServerWithCloudInit --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "os-reinstall": {
      "adminpass": "!QAZxsw2",
      "keyname": "KeyPair-1234",
      "metadata": {
        "BYOL": "",
        "__system__cmkid": "1189efbf-d48b-46ad-a823-94b942e2a000",
        "__system__encrypted": "0",
        "user_data": "IyEvYmluL2Jhc2gKL2Jpbi9zdQplY2hvICJJIGFtIGluIHlvdSEiCg=="
      },
      "mode": "withStopServer",
      "userid": "7e25b1da389f4697a79df3a0e5bd6666"
    }
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS ReinstallServerWithCloudInit --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Specifies the ID of an asynchronous request task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "70a599e0-31e7-49b7-b260-868f441e862b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
