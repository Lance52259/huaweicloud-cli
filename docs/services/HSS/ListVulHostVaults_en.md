# ListVulHostVaults

This API is used to query the list of server vaults corresponding to vulnerability handling.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vulnerability/backup/host-vaults`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --backup_info_id
    required    string    query    **Definition**
    ID of the backup information corresponding to the vulnerability handling
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    
    **Default Value**
    N/A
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
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListVulHostVaults --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListVulHostVaults --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "backup_info_id": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListVulHostVaults --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    The value range is 0 to 10,000.
  data_list.[N].host_id
    string    **Definition**
    Server ID.
    **Range**
    Length: 1 to 128 characters
  data_list.[N].host_name
    string    **Definition**
    Server name
    **Range**
    Length: 1 to 256 characters
  data_list.[N].public_ip
    string    **Definition**
    Server EIP.
    **Range**
    Length: 1 to 128 characters
  data_list.[N].private_ip
    string    **Definition**
    Private IP address of the server.
    **Range**
    Length: 1 to 128 characters
  data_list.[N].asset_value
    string    **Definition**
    Server asset importance.
    **Range**
    - **important**: important asset
    - **common**: common asset
    - **test**: test asset
  data_list.[N].default_backup_name_suffix
    string    **Definition**
    Suffix of the default backup name.
    **Range**
    Length: 0 to 32 characters
  data_list.[N].default_vault.vault_name
    string    **Definition**
    Vault name
    **Range**
    Length: 1 to 128 characters
  data_list.[N].default_vault.vault_id
    string    **Definition**
    Vault ID.
    **Range**
    Length: 1 to 128 characters
  data_list.[N].vaults.[N].vault_name
    string    **Definition**
    Vault name
    **Range**
    Length: 1 to 128 characters
  data_list.[N].vaults.[N].vault_id
    string    **Definition**
    Vault ID.
    **Range**
    Length: 1 to 128 characters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "asset_value": "common",
      "default_backup_name_suffix": "a09f",
      "default_vault": {
        "vault_id": "b4xxxxa1-xxxx-402d-xxxx-124xxxxxx1e0",
        "vault_name": "vault-4f87"
      },
      "host_id": "caxxxxad-xxxx-4d46-xxxx-686xxxxxx515",
      "host_name": "my-host",
      "private_ip": "192.168.9.9",
      "public_ip": "100.99.9.9",
      "vaults": [
        {
          "vault_id": "b4xxxxa1-xxxx-402d-xxxx-124xxxxxx1e0",
          "vault_name": "vault-4f87"
        }
      ]
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
