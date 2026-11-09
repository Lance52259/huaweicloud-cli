# PushFile

This asynchronous API is used to push a file to the cloud phone file system. The file is downloaded and decompressed by the system, and then the decompressed content is pushed to the root directory of the cloud phone. Only .tar files can be pushed. You need to upload the .tar files to your OBS bucket in advance. [Before calling this API, ensure that the CPH service has been authorized to operate OBS buckets. For details, see [Delegating CPH to Operate OBS Buckets](https://support.huaweicloud.com/intl/en-us/bestpractice-cph/cph_bp_0050.html).](tag:hws)
- The management plane performance is limited. Executing ADB commands in batches on the same cloud phone server blocks the execution of other tasks on the cloud phone.
- You can only push files up to 6 GB in an OBS bucket to cloud phones. If you push a file that exceeds 6 GB, an error message will be returned.
- Due to restrictions of the cloud phone OS, pushing files to the system disk of a cloud phone may fail. You are advised to push files to the cloud phone data disk. When packaging a .tar file, place the file to be pushed in the **data/** directory created on the local host and compress the file (for example, **tar -cvf data.tar data**) to ensure that the file is pushed to the data disk of the cloud phone.

- Service: CPH (CPH)
- API Version: v1
- Request: `POST 01 /v1/{{project_id}}/cloud-phone/phones/commands`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --command
    required    string    body    This parameter is fixed at **push**.
  --content
    required    string    body    (Only .tar files can be pushed.) Specify the .tar files in the Object Storage Service (OBS) bucket.
    The file name can contain a maximum of 1,024 bytes, including only letters, digits, underscores (_), dots (.), slashes (/), colons (:), and hyphens (-). File format: obs://obs-bucket-name/obs-file-path/file.tar. The file path corresponds to the object path in the OBS bucket.
  --phone_ids.[N]
    optional    array<string>    body    Specifies the ID list of cloud phones.
    This parameter is mandatory when there is no parameter **server_ids**. If there is parameter **server_ids**, set **phone_ids** only.
  --server_ids.[N]
    optional    array<string>    body    Specifies the ID list of cloud phone servers.
    This parameter is mandatory when there is no parameter **phone_ids**. If there is parameter **phone_ids**, set **phone_ids** only.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPH PushFile --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPH PushFile --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "command": "string",
    "content": "obs://obs-bucket-name/obs-file-path/file.tar",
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
hcloud CPH PushFile --cli-profile=profileName --cli-jsonInput=request.json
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
