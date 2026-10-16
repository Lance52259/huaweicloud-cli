# BatchImportCloudPhoneData

This asynchronous API is used to restore data to cloud phones in batches. [Before calling this API, ensure that the CPH service has been authorized to operate OBS buckets. For details, see [Delegating CPH to Operate OBS Buckets](https://support.huaweicloud.com/intl/en-us/bestpractice-cph/cph_bp_0050.html).](tag:hws)

Data exported from a cloud phone running a later Android version cannot be restored on a cloud phone running an earlier Android version. Data exported from a cloud phone of an earlier Android version can be restored on a cloud phone of a later Android version. However, there may be compatibility issues in a few scenarios. It is recommended that you export and restore data between cloud phones of the same Android version.

When a cloud phone is in use, it stores data in its cache. If you try to run restored files without restarting the cloud phone, you may experience access issues or application crashes. To avoid this and ensure stable performance, restart the cloud phone after successful restoration.

- Service: CPH (CPH)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cloud-phone/phones/batch-restore`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --restore_infos.[N].bucket_name
    required    string    body    Specifies the name of the OBS bucket for storing the exported data.
    A valid OBS bucket name contains 3 to 63 characters, including only lowercase letters, digits, hyphens (-), and periods (.).
  --restore_infos.[N].object_path
    required    string    body    Specifies the OBS path for storing the exported data.
    The value must comply with the OBS path naming specifications and can contain a maximum of 1024 characters.
  --restore_infos.[N].phone_id
    required    string    body    Specifies the cloud phone ID.
```

## Examples

```bash
hcloud CPH BatchImportCloudPhoneData --cli-profile=profileName --project_id=value --restore_infos.[N].bucket_name=value --restore_infos.[N].object_path=value --restore_infos.[N].phone_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
