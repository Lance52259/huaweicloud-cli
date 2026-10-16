# UpdateVDC

Update VDC information. Only the VDC name and description can be updated.
This API has been discarded. It can be replaced by PUT /rest/vdc/v3.1/vdcs/{vdc_id}.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://ip:port/rest/vdc/v3.0/vdcs/113f4394-2f54-472f-b03f-aacbd98f9cb4"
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
- Request: `PUT /rest/vdc/v3.0/vdcs/{{vdc_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --vdc_id
    required    string    path    VDC ID,A string of 1 to 36 characters that contain lowercase letters, digits, and hyphens (-).
  --vdc.name
    required    string    body    Indicates the VDC name. The value of this parameter can contain 1 to 64 characters, and cannot start with a digit, op_, or shadow_. Only letters (case-insensitive), digits, and underscores (_) are allowed.
  --vdc.description
    optional    string    body    Indicates the description. The value can contain 0 to 255 characters excluding angle brackets (<>).
  --vdc.extra
    optional    string    body    Indicates the extended information, which can contain 0 to 1024 characters.
  --vdc.is_domain
    optional    boolean    body    Indicates whether to modify the tenant information synchronously.
  --vdc.mfa_status
    optional    boolean    body    Indicates Whether the user under the tenant has enabled two-factor authentication, false is not enabled by default.
  --vdc.processes.process_id
    optional    string    body    Indicates the approval process ID, which can contain 1 to 36 characters.
  --vdc.processes.status
    optional    string    body    Indicates the association operation. The value can be add, modify, or delete.
```

## Examples

1. Run `hcloud ManageOneSCHCS UpdateVDC --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateVDC --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "vdc": {
      "description": "value",
      "extra": "value",
      "is_domain": true,
      "mfa_status": true,
      "name": "value",
      "processes": {
        "process_id": "value",
        "status": "value"
      }
    }
  },
  "path": {
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateVDC --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "vdc": {
    "description": "",
    "domain_id": "385782ab956f4c4bac6c337c9cf1dff2",
    "id": "91ba27bc-6375-46a5-85b7-f836a7fc6be2",
    "level": 1,
    "name": "a0000dkvdc",
    "upper_vdc_id": "0"
  }
}
```

## Common Error Codes

No built-in error code data for this service.
