# SetVaultResource

This API is used to enable or disable auto backup for a vault.

- Service: CBR (CBR)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/vaults/{{vault_id}}/set-resources`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vault_id
    required    string    path    Vault ID
  --action
    required    string    body    Action for setting vault resources
  --resource_ids.[N]
    required    array<string>    body    IDs of the resources to be set
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR SetVaultResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR SetVaultResource --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "suspend",
    "resource_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "vault_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBR SetVaultResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  set_resource_ids.[N]
    array<string>    IDs of the resources set in this operation
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "set_resource_ids": [
    "2b076f26-391f-40fa-bf71-a798940facbb",
    "dfx76f26-391f-40fa-bf71-a798940facaa"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
