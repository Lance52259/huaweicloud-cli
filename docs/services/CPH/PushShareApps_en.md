# PushShareApps

This API is used to push tar. files of applications to the shared storage space. This function is available only on cloud phone servers that support application sharing. [Before calling this API, ensure that the CPH service has been authorized to operate OBS buckets. [For details, see [Delegating CPH to Operate OBS Buckets](https://support.huaweicloud.com/en-us/bestpractice-cph/cph_bp_0050.html).](tag:hws)

Note: Do not push the application package exported from an Android cloud phone server of a later version to an Android cloud phone server of an earlier version. Or, there may be compatibility issues. If you use a cloud phone server of the physical.kg1.4xlarge.a.cp specifications, ensure that the available shared storage space is greater than twice the size of the TAR package.

- Service: CPH (CPH)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cloud-phone/phones/share-apps`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --bucket_name
    required    string    body    Specifies the valid name of an OBS bucket, which can contain 3 to 63 characters, including only lowercase letters, digits, hyphens (-), and periods (.).
  --object_path
    required    string    body    A valid OBS object key can contain a maximum of 1024 characters. The value can contain only uppercase letters, lowercase letters, digits, dots (.), slashes (/), hyphens (-), underscores (_), plus signs (+), number signs (#), and equal signs (=).
    Only .tar files can be pushed. The file is pushed to the cloud phone based on the directory structure of the decompressed .tar file.
  --package_name
    required    string    body    Specifies the valid name of an application package.
  --server_ids.[N]
    required    array<string>    body    Specifies the ID list of cloud phone servers. The number of server IDs ranges from 1 to 100.
  --pre_install_app
    optional    integer    body    Indicates whether an application is pre-installed.
    - 1: pre-installed
    - 0: no (default)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPH PushShareApps --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPH PushShareApps --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bucket_name": "bucket",
    "object_path": "my_apps/test.tar",
    "package_name": "com.miniteck.miniworld",
    "pre_install_app": 0,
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
hcloud CPH PushShareApps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique request ID.
  jobs.[N].server_id
    string    Specifies the unique ID of a cloud phone server. This parameter is contained in tasks related to cloud phone servers.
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
      "server_id": "1234567b8bab40ffb711234cb80d0234"
    },
    {
      "job_id": "1564567b8bab40f34711234cb80d5678",
      "server_id": "1678567b8bab40f93711234cb80d0764"
    }
  ],
  "request_id": "6837531fd3f54550927b930180a706bf"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
