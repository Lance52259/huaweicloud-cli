# CreateVdcGroup

This API is used to create a VDC user group.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X POST -d "{json}" "https://ip:port/rest/vdc/v3.2/vdcs/{vdc_id}/groups"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/vdc/v3.2/vdcs/{{vdc_id}}/groups`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --vdc_id
    required    string    path    VDC ID,A string of 1 to 36 characters that contain lowercase letters, digits, and hyphens (-).
  --group.name
    required    string    body    Group name.The name cannot start with a digit.The value cannot be admin, power_user, or guest. Only letters (case-insensitive), digits, hyphens (-), and underscores (_) are allowed. The value of this parameter can contain 1 to 64 characters.
  --group.bind_vdc_user
    optional    boolean    body    Bind vdc user or not. The value can be true (default) or false. False indicates that the vdc user not bind to group.
  --group.description
    optional    string    body    Description information. A string of 0 to 255 characters that cannot contain angle brackets (<>).
```

## Examples

1. Run `hcloud ManageOneSCHCS CreateVdcGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CreateVdcGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "group": {
      "bind_vdc_user": true,
      "description": "value",
      "name": "value"
    }
  },
  "path": {
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS CreateVdcGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "group": {
    "create_at": 0,
    "description": null,
    "display_name": "fdfdgfdf",
    "domain_id": null,
    "domain_name": null,
    "id": "2dd96cc1300740d68e23dfbb28d8be9a",
    "is_inherited": false,
    "name": "fdfdgfdf",
    "tag": null,
    "type": null,
    "vdc_id": null,
    "vdc_level": 0,
    "vdc_name": null
  }
}
```

## Common Error Codes

No built-in error code data for this service.
