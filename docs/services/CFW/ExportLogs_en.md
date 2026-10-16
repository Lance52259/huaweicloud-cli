# ExportLogs

This API is used to export firewall logs.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cfw/{{fw_instance_id}}/logs/export`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    path    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --end_time
    required    integer    body    **Definition**
    End time.
    **Constraints**
    N/A
    **Range**
    Milliseconds-level timestamp.
    **Default Value**
    N/A
  --log_type
    required    string    body    **Definition**
    Log type.
    **Constraints**
    N/A
    **Range**
    **internet** (north-south logs), **nat** (NAT logs), **vpc** (east-west logs), or **vgw** (VGW logs)
    **Default Value**
    N/A
  --start_time
    required    integer    body    **Definition**
    Start time.
    **Constraints**
    N/A
    **Range**
    Milliseconds-level timestamp.
    **Default Value**
    N/A
  --type
    required    string    body    **Definition**
    Log type.
    **Constraints**
    N/A
    **Range**
    **attack** (attack logs), **acl** (access control logs), **flow** (traffic logs), or **url** (URL logs)
    **Default Value**
    N/A
  --filters.[N].field
    optional    string    body    **Definition**
    Log field, for example, **src_ip**.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --filters.[N].operator
    optional    string    body    **Definition**
    Operator.
    **Constraints**
    N/A
    **Range**
    **equal**
    **not_equal**
    **contain**
    **starts_with**
    **Default Value**
    N/A
  --filters.[N].values.[N]
    optional    array<string>    body    **Definition**
    Value.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --time_zone
    optional    string    body    **Definition**
    Time zone.
    **Constraints**
    N/A
    **Range**
    "GMT+08:00"
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud CFW ExportLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ExportLogs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "end_time": 1,
    "filters": [
      {
        "field": "value",
        "operator": "value",
        "values": [
          {}
        ]
      }
    ],
    "log_type": "value",
    "start_time": 1,
    "time_zone": "value",
    "type": "value"
  },
  "path": {
    "fw_instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CFW ExportLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
        -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
