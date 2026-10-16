# ResizeVolume

This API is used to expand the capacity of a pay-per-use or yearly/monthly disk.

- 
- 
- 
- 
-

- Service: EVS (EVS)
- API Version: v2
- Request: `POST /v2.1/{{project_id}}/cloudvolumes/{{volume_id}}/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --volume_id
    required    string    path    The disk ID.
  --os-extend.new_size
    required    integer    body    The new disk size, in GiB. This parameter value must be greater than the original disk size and less than the maximum size allowed for a disk.
    The maximum disk size:
    - Data disk: 32,768 GiB
    - System disk: 1,024 GiB
  --bssParam.cloudServiceConsoleURL
    optional    string    body    The URL used to switch to the cloud service console to view information after the subscription is complete.
  --bssParam.isAutoPay
    optional    string    body    Whether to pay immediately. This parameter is valid only when the disk is billed on a yearly/monthly basis. The default value is **false**.
    Values:
    - **true**: An order is immediately paid from the account balance.
    - **false**: An order is not paid immediately after being created.
```

## Examples

1. Run `hcloud EVS ResizeVolume --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EVS ResizeVolume --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bssParam": {
      "cloudServiceConsoleURL": "value",
      "isAutoPay": "value"
    },
    "os-extend": {
      "new_size": 1
    }
  },
  "path": {
    "project_id": "value",
    "volume_id": "value"
  }
}
```

```bash
hcloud EVS ResizeVolume --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    The task ID. This parameter is returned when the disk is billed on a pay-per-use basis.
    
    > 
    
    > 
    
    >
    >[To query the task status, see [Querying Task Status](https://support.huaweicloud.com/en-us/api-evs/evs_04_0054.html).](tag:hws)
    >[To query the task status, see [Querying Task Status](https://support.huaweicloud.com/intl/en-us/api-evs/evs_04_0054.html).](tag:hws_hk)
  order_id
    string    The order ID. This parameter is returned when the disk is billed on a yearly/monthly basis.
    
    > 
    
    > 
    
    >[If you need to pay for the order, see "Paying for the Order of Yearly/Monthly Resources."](tag:hws)
    >[If you need to pay for the order, see [Paying Yearly/Monthly Product Orders](https://support.huaweicloud.com/intl/en-us/api-oce/api_order_00016.html).](tag:hws_hk)
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "70a599e0-31e7-49b7-b260-868f441e862b"
}
```
### Error response example (HTTP 400)

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
