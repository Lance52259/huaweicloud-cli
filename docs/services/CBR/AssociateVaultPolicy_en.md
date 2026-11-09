# AssociateVaultPolicy

This API is used to bind a policy to a vault.

- Service: CBR (CBR)
- API Version: v1
- Request: `POST /v3/{{project_id}}/vaults/{{vault_id}}/associatepolicy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vault_id
    required    string    path    Vault ID
  --add_policy_ids.[N]
    optional    array<string>    body    IDs of the newly associated policies. Either policy_id or add_policy_ids can be specified in a request.
  --destination_vault_id
    optional    string    body    Destination vault ID. This parameter is used and mandatory only when a replication policy is set.
  --policy_id
    optional    string    body    Policy ID. Specify either **policy_id** or **add_policy_ids** in a request.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR AssociateVaultPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR AssociateVaultPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "add_policy_ids": [
      {}
    ],
    "destination_vault_id": "string",
    "policy_id": "string"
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
hcloud CBR AssociateVaultPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  associate_policy.destination_vault_id
    string    Vault ID of the destination region. This parameter is available only when a replication policy is configured.
  associate_policy.policy_id
    string    Configured policy ID
  associate_policy.vault_id
    string    Vault ID for configuring the policy ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "associate_policy": {
    "policy_id": "7075c397-25a0-43e2-a83a-bb16eaca3ee5",
    "vault_id": "2402058d-8373-4b0a-b848-d3c0dfdc71a8"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
