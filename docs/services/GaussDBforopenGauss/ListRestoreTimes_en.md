# ListRestoreTimes

This API is used to query the restoration time range.
If the backup retention period has been set to a long period, you are advised to set the query date.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/restore-time`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --date
    required    string    query    Date to be queried. The value is in the "yyyy-mm-dd" format, and the time zone is UTC.
```

## Examples

```bash
hcloud GaussDBforopenGauss ListRestoreTimes --cli-profile=profileName --project_id=value --instance_id=value --date=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  restore_time.[N].start_time
    integer    Start time of the restoration time range in the UNIX timestamp format. The unit is millisecond and the time zone is UTC.
  restore_time.[N].end_time
    integer    End time of the restoration time range in the UNIX timestamp format. The unit is millisecond and the time zone is UTC.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "restore_time": [
    {
      "end_time": 1532742139000,
      "start_time": 1532001446987
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
