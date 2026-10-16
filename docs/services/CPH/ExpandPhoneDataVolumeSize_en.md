# ExpandPhoneDataVolumeSize

This API is used to expand data disks of a cloud phone.
[-Note: This API will incur charges for the increased capacity, which is not included in the free storage quota of the server.](tag:hc,hk,cmcc,ctc)

- Service: CPH (CPH)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cloud-phone/phones/expand-volume`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --phones.[N].new_size
    required    integer    body    Specifies the new capacity of the cloud phone data disk after expansion, in GiB. The new capacity must be greater than or equal to the original capacity and less than the maximum allowed capacity, 32,768 GiB.
  --phones.[N].phone_id
    required    string    body    Specifies the cloud phone ID.
```

## Examples

```bash
hcloud CPH ExpandPhoneDataVolumeSize --cli-profile=profileName --project_id=value --phones.[N].new_size=1 --phones.[N].phone_id=value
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
    },
    {
      "error_code": "CPS.0004",
      "error_msg": "Parameter: phone_id is invalid.",
      "phone_id": "1678567b8bab40f93711234cb80d0764"
    }
  ],
  "request_id": "6837531fd3f54550927b930180a706bf"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
