# MigrateUser

This API is used to migrate a user to a specified VDC.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X PUT "/rest/vdc/v3.1/users/59403875640e460a8a7fd1d52aca3e22/migrate-vdc/2eee1435-7074-4a55-83e6-3e14b62f5c20" 
```
|SLA Item|Definition|
|-----|-----|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/vdc/v3.1/users/{{user_id}}/migrate-vdc/{{vdc_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --user_id
    required    string    path    User ID. A string of 1 to 36 characters.
  --vdc_id
    required    string    path    VDC ID.
  --is_remove_app
    required    string    body    Whether to automatically remove authorization for 1.0 apps. The value can be true (default) or false.
```

## Examples

```bash
hcloud ManageOneSCHCS MigrateUser --cli-profile=profileName --user_id=value --vdc_id=value --is_remove_app=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
