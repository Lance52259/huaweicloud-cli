# RemoveVaultResource

This API is used to dissociate resources from a vault.

- Service: CBR (CBR)
- API Version: v1
- Request: `POST /v3/{{project_id}}/vaults/{{vault_id}}/removeresources`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vault_id
    required    string    path    Vault ID
  --resource_ids.[N]
    required    array<string>    body    IDs of the resources to be removed
    Minimum length: 1
    Maximum length: 256
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR RemoveVaultResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR RemoveVaultResource --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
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
hcloud CBR RemoveVaultResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  remove_resource_ids.[N]
    array<string>    Removed resource IDs
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "remove_resource_ids": [
    "97595625-198e-4e4d-879b-9d53f68ba551"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
