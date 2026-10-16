# PushShareFiles

This API is used to push files to the shared storage space. This function is available only on cloud phones that support storage sharing. [Before calling this API, ensure that the CPH service has been authorized to operate OBS buckets. For details, see [Delegating CPH to Operate OBS Buckets](https://support.huaweicloud.com/intl/en-us/bestpractice-cph/cph_bp_0050.html).](tag:hws)

- Service: CPH (CPH)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cloud-phone/phones/share-files`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --bucket_name
    required    string    body    Specifies the valid name of an OBS bucket, which can contain 3 to 63 characters, including only lowercase letters, digits, hyphens (-), and periods (.). This parameter is only used by the API for pushing shared storage.
  --object_path
    required    string    body    Valid OBS object path. The maximum length is 1024 characters. The value can contain only uppercase letters, lowercase letters, digits, dots (.), slashes (/), hyphens (-), underscores (_), plus signs (+), number signs (#), and equal signs (=).Only .tar files can be pushed. The file is pushed to the cloud phone based on the directory structure of the decompressed .tar file. Currently, only the /data and /cache directories can be pushed. This parameter is used only by the interface for pushing shared storage.
  --server_ids.[N]
    required    array<string>    body    Specifies the ID list of cloud phone servers.
```

## Examples

1. Run `hcloud CPH PushShareFiles --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPH PushShareFiles --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bucket_name": "value",
    "object_path": "value",
    "server_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CPH PushShareFiles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
