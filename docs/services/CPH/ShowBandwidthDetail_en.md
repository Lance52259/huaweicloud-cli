# ShowBandwidthDetail

This API is used to query the bandwidth used by a cloud phone. This API applies only to cloud phone servers that use system-defined networks.

- Service: CPH (CPH)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cloud-phone/bandwidths`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Specifies the number of resources returned on each page. The value ranges from **1** to **100** (default). Generally, this parameter is set to **10**, **20**, or **50**.
  --offset
    optional    integer    query    If the offset is **0** (default value) or an integer greater than 0, all resources after the offset will be queried.
```

## Examples

```bash
hcloud CPH ShowBandwidthDetail --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique request ID.
  band_widths.[N].band_width_name
    string    Specifies the bandwidth name of the cloud phone server.
  band_widths.[N].band_width_id
    string    Specifies the unique identifier of the bandwidth used by the cloud phone server.
  band_widths.[N].band_width_size
    integer    Specifies the bandwidth size of the cloud phone server.
  band_widths.[N].band_width_charge_mode
    integer    Specifies the billing mode of the cloud phone server bandwidth.
    
    - 0: bandwidth (charged by bandwidth)
    
    - 1: traffic (charged by traffic)
  band_widths.[N].band_width_share_type
    integer    Specifies the bandwidth type of the cloud phone server.
    
    - 0: per, exclusive bandwidth
    - 1: whole, shared bandwidth
  band_widths.[N].create_time
    string    Time when the bandwidth is created,
    
    The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
  band_widths.[N].update_time
    string    Bandwidth Update Time,
    
    The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "band_widths": [
    {
      "band_width_id": "70bb40-bef5-0e4a-14b116-a5a527fd7432",
      "band_width_name": "BANDWIDTH_70bb40bef50e4a14b116a5a527fd7432",
      "band_width_share_type": 1,
      "band_width_size": 300,
      "create_time": "2017-10-10T00:00:00Z",
      "update_time": "2018-11-12T00:00:00Z"
    }
  ],
  "request_id": "70bb40bef50e4a14b116a5a527fd7432"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
