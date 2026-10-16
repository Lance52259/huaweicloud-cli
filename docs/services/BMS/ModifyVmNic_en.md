# ModifyVmNic

Modify port

- Service: BMS (BMS)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/baremetalservers/nics/{{nic_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --nic_id
    required    string    path    -
  --nic.device_owner
    optional    string    body    -
  --nic.ip_addresses.[N]
    optional    array<string>    body    -
  --nic.reverse_binding.[N]
    optional    array<boolean>    body    -
  --nic.subnet_id
    optional    string    body    -
```

## Examples

1. Run `hcloud BMS ModifyVmNic --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BMS ModifyVmNic --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "nic": {
      "device_owner": "value",
      "ip_addresses": [
        {}
      ],
      "reverse_binding": [
        {}
      ],
      "subnet_id": "value"
    }
  },
  "path": {
    "nic_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud BMS ModifyVmNic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  port_id
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "port_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
