# BatchExportCloudPhoneData

This asynchronous API is used to export data from cloud phones in batches. [Before calling this API, ensure that the CPH service has been authorized to operate OBS buckets. For details, see [Delegating CPH to Operate OBS Buckets](https://support.huaweicloud.com/intl/en-us/bestpractice-cph/cph_bp_0050.html).](tag:hws)

- Service: CPH (CPH)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cloud-phone/phones/batch-storage`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --storage_infos.[N].bucket_name
    required    string    body    Specifies the name of the OBS bucket for storing the exported data.
    A valid OBS bucket name contains 3 to 63 characters, including only lowercase letters, digits, hyphens (-), and periods (.).
  --storage_infos.[N].include_files.[N]
    required    array<string>    body    Absolute path from which data is to be exported. The value can contain a maximum of 4,096 characters. Only data in the **/data** and **cache** directories can be exported. Only letters, digits, periods (.), slashes (/), hyphens (-), underscores (_), plus signs (+), number signs (#), asterisk (*), and equal signs (=) are allowed. [When a file is exported and packaged, only the metadata such as the file permission, owner, and tag at the last level of the file path is retained. If there are requirements on the permission of the file's upper-level directory, see [Cloud Phone Data Backup and Restoration] (https://support.huaweicloud.com/en-us/api-cph/cph_api_0801.html).](tag:hws)
  --storage_infos.[N].object_path
    required    string    body    Specifies the OBS path for storing the exported data.
    The value must comply with the OBS path naming specifications and can contain a maximum of 1024 characters. Currently, only uppercase letters, lowercase letters, digits, dots (.), slashes (/), hyphens (-), underscores (_), plus signs (+), number signs (#), and equal signs (=) are supported.
  --storage_infos.[N].phone_id
    required    string    body    Specifies the cloud phone ID.
  --storage_infos.[N].exclude_files.[N]
    optional    array<string>    body    Specifies the path from which data cannot be exported. **exclude_files** has a higher priority than **include_files**. If the two parameters conflict with each other, **exclude_files** takes effect.
    The path requirements are the same as those for **include_files**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPH BatchExportCloudPhoneData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPH BatchExportCloudPhoneData --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "storage_infos": [
      {
        "bucket_name": "string",
        "exclude_files": [
          {}
        ],
        "include_files": [
          {}
        ],
        "object_path": "string",
        "phone_id": "string"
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
hcloud CPH BatchExportCloudPhoneData --cli-profile=profileName --cli-jsonInput=request.json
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
    }
  ],
  "request_id": "6837531fd3f54550927b930180a706bf"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
