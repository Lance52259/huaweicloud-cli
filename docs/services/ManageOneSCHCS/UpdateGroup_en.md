# UpdateGroup

Update group.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X PUT -d "{json}" "https://ip:port/rest/vdc/v3.2/groups/2ab7110a69b24b91861264b62ab36e23"
```
|SLA Item|Definition|
|-----|-----|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|90 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/vdc/v3.2/groups/{{group_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    string    path    Group ID.
  --group.description
    optional    string    body    Description information. A string of 0 to 255 characters that cannot contain angle brackets (<>).
  --group.name
    optional    string    body    Group name.The name cannot start with a digit.The value cannot be admin, power_user, or guest. Only letters (case-insensitive), digits, hyphens (-), and underscores (_) are allowed. The value of this parameter can contain 1 to 64 characters.
```

## Examples

```bash
hcloud ManageOneSCHCS UpdateGroup --cli-profile=profileName --group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
