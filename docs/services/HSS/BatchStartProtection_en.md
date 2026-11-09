# BatchStartProtection

This API is used to enable ransomware prevention for multiple servers at a time. If you want to enable backup, ensure CBR is available in the region.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/ransomware/protection/batch-open`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --backup_protection_status
    required    string    body    Whether to back up data on the server. Its value can be:
      - closed
      - opened
      If server backup is enabled, vault_id is mandatory.
  --host_id_list.[N]
    required    array<string>    body    IDs of servers where protection is enabled
  --operating_system
    required    string    body    OS. Its value can be:
      - Windows
      - Linux
  --ransom_protection_status
    required    string    body    Whether ransomware protection is enabled. Its value can be:
      - closed
      - opened
    If this parameter is enabled, protection_policy_id must be specified.
  --protection_policy_id
    optional    string    body    Protection policy ID. This parameter is mandatory if **ransom_protection_status** is **opened**.
  --vault_id
    optional    string    body    ID of the repository to be bound. This parameter is mandatory if backup_protection_status is opened.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS BatchStartProtection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS BatchStartProtection --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "backup_protection_status": "string",
    "host_id_list": [
      {}
    ],
    "operating_system": "string",
    "protection_policy_id": "string",
    "ransom_protection_status": "string",
    "vault_id": "string"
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
hcloud HSS BatchStartProtection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
