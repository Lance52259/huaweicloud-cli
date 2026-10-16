# ListMeasureUnits

This API is used to query the resource usage, measurement unit for the duration and amount of a yearly/monthly resource, as well as the measurement unit type on the self-built platform.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `GET /v2/bases/measurements`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Language:zh_CN: Chinese.en_US: English.Default value: zh_CN
```

## Examples

```bash
hcloud BSSINTL ListMeasureUnits --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  measure_units.[N].measure_id
    integer    Measurement unit ID. For example, 10 indicates GB.
  measure_units.[N].measure_name
    string    Measurement unit name, which is returned based on the language type. Example: GB.
  measure_units.[N].abbreviation
    string    Abbreviation of a measurement unit name. For example, the abbreviation of GB is GB.
  measure_units.[N].measure_type
    integer    Measurement type. 1: Currency 2: Duration 3: Traffic 4: Quantity 7: Capacity 9: Number of lines 10: Period 11: Frequency 12: Count 16: Bandwidth 19: Bandwidth (1000) 20: Performance test usage 27: Number of cores x Duration 28: Memory x Duration 29: IOPS x Duration 30: Throughput x Duration 31: Number/Duration 40: Traffic (1000) 41: 1K tokens 108: Quantity × Duration
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
