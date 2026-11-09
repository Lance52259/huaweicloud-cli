# UpdateAntiVirusRule

This API is used to modify an antivirus rule.

- Service: CFW (CFW)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/anti-virus/rule`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW UpdateAntiVirusRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW UpdateAntiVirusRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "object_id": "string",
    "scan_protocol_configs": [
      {
        "action": 0,
        "protocol_type": 0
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW UpdateAntiVirusRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
