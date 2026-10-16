# ListConversions

This API is used to query the measurement unit number system on the partner sales platform.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `GET /v2/bases/conversions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Language,This parameter is reserved. zh_CN: Chinese en_US: English. Default value: zh_CN
  --measure_type
    optional    integer    query    Measurement type. 1: Currency 2: Duration 3: Traffic 4: Quantity 7: Capacity 9: Number of lines 10: Period 11: Frequency 12: Count 16: Bandwidth 19: Bandwidth (1000) 20: Performance test usage 27: Number of cores x Duration 28: Memory x Duration 29: IOPS x Duration 30: Throughput x Duration 31: Number/Duration 40: Traffic (1000) 41: 1K tokens 108: Quantity × Duration If this parameter is not included in the request parameters, is left empty, or is set to null, it cannot be used as a filter criterion. It cannot be set to "".
```

## Examples

```bash
hcloud BSSINTL ListConversions --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  conversions.[N].measure_id
    integer    Measurement unit ID. For example, 10 indicates GB.
  conversions.[N].ref_measure_id
    integer    Measurement unit ID after conversion. For example, 11 indicates MB.
  conversions.[N].conversion_ratio
    integer    Conversion ratio. Example: If the measurement unit is GB and the target unit is MB, the conversion ratio is 1024 (1 GB = 1024 MB).
  conversions.[N].measure_type
    integer    Measurement type. 1: currency2: duration3: traffic4: quantity7: capacity9: number of lines10: period11: frequency12: number16: bandwidth17: capacity-duration18: query rate19: bandwidth (1000)20: performance test usage21: area22: video23: throughput25: test type
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "conversions": [
    {
      "conversion_ratio": 1024,
      "measure_id": 10,
      "measure_type": 3,
      "ref_measure_id": 11
    },
    {
      "conversion_ratio": 1440,
      "measure_id": 0,
      "measure_type": 2,
      "ref_measure_id": 5
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
