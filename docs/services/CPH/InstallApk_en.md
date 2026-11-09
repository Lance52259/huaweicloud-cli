# InstallApk

This asynchronous API is used to install APK files on cloud phones. The system downloads specified APK files and installs them on the cloud phones.
Both single-APK and multiple-APK applications can be installed. You can run the **install** command to install a single-APK application. Only one APK can be installed at a time. If multiple APKs need to be installed, only the first APK will be successfully installed. You can run the **install-multiple** command to install a multiple-APK application (a single APK is split into multiple APKs). Only multiple APKs of the same application can be installed at a time. [Before calling this API, ensure that the CPH service has been authorized to operate OBS buckets. For details, see [Delegating CPH to Operate OBS Buckets](https://support.huaweicloud.com/en-us/bestpractice-cph/cph_bp_0050.html).](tag:hws)
- The management plane performance is limited. Executing ADB commands in batches on the same cloud phone server blocks the execution of other tasks on the cloud phones.
- You can only install an APK no larger than 2 GB. If an APK exceeds 2 GB is installed, an error message will be returned.

- Service: CPH (CPH)
- API Version: v1
- Request: `POST 02 /v1/{{project_id}}/cloud-phone/phones/commands`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --command
    required    string    body    To install a single APK, set this parameter to install. To install multiple APKs, set this parameter to install-multiple.
  --content
    required    string    body    Specifies the APK file in the specified OBS bucket. (The APK file must be uploaded to the specified bucket in advance.)
    Only letters, digits, underscores (_), periods (.), slashes (/), colons (:), and hyphens (-) are allowed. Only .apk files can be pushed.
    
    In single-APK scenarios, only one APK file can be installed, and the maximum length is 1,024 bytes. In multi-APK scenarios, a maximum of 50 APK files separated by spaces can be installed, and the maximum length is 8,100 bytes.
  --phone_ids.[N]
    optional    array<string>    body    Specifies the ID list of cloud phones.
    This parameter is mandatory when there is no parameter **server_ids**. If there is parameter **server_ids**, set **phone_ids** only.
  --server_ids.[N]
    optional    array<string>    body    Specifies the ID list of cloud phone servers.
    This parameter is mandatory when there is no parameter **phone_ids**. If there is parameter **phone_ids**, set **phone_ids** only.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPH InstallApk --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPH InstallApk --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "command": "string",
    "content": "obs://obs-bucket-name/obs-file-path/file.apk",
    "phone_ids": [
      {}
    ],
    "server_ids": [
      {}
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
hcloud CPH InstallApk --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique request ID.
  jobs.[N].phone_id
    string    Specifies the unique ID of a cloud phone. This parameter is contained in tasks related to cloud phones.
  jobs.[N].job_id
    string    Specifies the unique ID of a task.
  jobs.[N].error_code
    string    Specifies the error code.
  jobs.[N].error_msg
    string    Specifies the error message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "job_id": "1564567b8bab40f34711234cb80d0123",
      "phone_id": "1234567b8bab40ffb711234cb80d0234"
    },
    {
      "job_id": "1564567b8bab40f34711234cb80d5678",
      "phone_id": "1678567b8bab40f93711234cb80d0764"
    }
  ],
  "request_id": "6837531fd3f54550927b930180a706bf"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
