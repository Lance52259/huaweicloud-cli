# UpdateAntiVirusRule

This API is used to modify an antivirus rule.

- Service: CFW (CFW)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/anti-virus/rule`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --object_id
    optional    string    body    Protected object ID.
  --scan_protocol_configs.[N].action
    optional    integer    body    Antivirus action: **0** (observe), **1** (block), or **2** (disable).
  --scan_protocol_configs.[N].protocol_type
    optional    integer    body    Protocol type. The value can be 0** (HTTP), **1** (SMTP), **2** (POP3), **3** (IMAP4), **4** (FTP), **5** (SMB), **6** (malicious access), or **7** (IM).
```

## Examples

1. Run `hcloud CFW UpdateAntiVirusRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW UpdateAntiVirusRule --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "object_id": "value",
    "scan_protocol_configs": [
      {
        "action": 1,
        "protocol_type": 1
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud CFW UpdateAntiVirusRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    Data ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "1b90f031-0c7b-4f25-95e2-b6d9940d269e"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
