# ShowAntiVirusRule

This API is used to obtain information about antivirus rules.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/anti-virus/rule`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    Number of records displayed on each page. The value ranges from 1 to 1024.
  --object_id
    required    string    query    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). In the return value, find the ID in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects). If **type** is **0**, **object_id** is the ID of a protected object on the Internet border. If **type** is **1**, **object_id** is the ID of a protected object on the VPC border. Here, a protected object ID whose **type** is **1** is used. You can obtain the value of **type** from **data.records.protect_objects.type** (The period [.] is used to separate different levels of objects).
  --offset
    required    integer    query    Offset, which specifies the start position of the record to be returned. The value must be a number greater than 0. For the first page, its value is null. For other pages, its value is not null.
  --engine_type
    optional    integer    query    This field is deprecated.
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
```

## Examples

1. Run `hcloud CFW ShowAntiVirusRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ShowAntiVirusRule --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "engine_type": 1,
    "enterprise_project_id": "value",
    "limit": 1,
    "object_id": "value",
    "offset": 1
  }
}
```

```bash
hcloud CFW ShowAntiVirusRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    Antivirus rule ID.
  data.name
    string    Antivirus rule name.
  data.scan_protocol_configs.[N].action
    integer    Antivirus action: **0** (observe), **1** (block), or **2** (disable).
  data.scan_protocol_configs.[N].protocol_type
    integer    Protocol type. The value can be 0** (HTTP), **1** (SMTP), **2** (POP3), **3** (IMAP4), **4** (FTP), **5** (SMB), **6** (malicious access), or **7** (IM).
  data.total
    integer    Total number of items in the antivirus scan protocol list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "scan_protocol_configs": [
      {
        "action": 0,
        "protocol_type": 0
      },
      {
        "action": 1,
        "protocol_type": 1
      },
      {
        "action": 2,
        "protocol_type": 2
      },
      {
        "action": 2,
        "protocol_type": 4
      },
      {
        "action": 2,
        "protocol_type": 3
      },
      {
        "action": 2,
        "protocol_type": 6
      },
      {
        "action": 2,
        "protocol_type": 5
      }
    ],
    "total": 7
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
