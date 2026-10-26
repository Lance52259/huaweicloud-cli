# ShowAntiVirusRule

This API is used to obtain information about antivirus rules.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/anti-virus/rule`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ShowAntiVirusRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ShowAntiVirusRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ShowAntiVirusRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
