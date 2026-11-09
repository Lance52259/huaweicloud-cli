# UpdateAccessPolicy

Updates a specified access policy.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/access-policy/{{access_policy_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --access_policy_id
    required    string    path    Access policy ID.
  --ip_white_list.[N].ip_address
    optional    string    body    IP address.
  --ip_white_list.[N].subnet_mask
    optional    string    body    Subnet mask.
  --is_block_all
    optional    boolean    body    Whether the IP address whitelist prohibits access from all IP addresses.
  --is_enable
    optional    boolean    body    Whether the IP address whitelist takes effect.
  --operation_type
    optional    string    body    Operation type.
    - **ADD_IP**: adding an IP address
    - **DELETE_IP**: deleting an IP address
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace UpdateAccessPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateAccessPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ip_white_list": [
      {
        "ip_address": "string",
        "subnet_mask": "string"
      }
    ],
    "is_block_all": true,
    "is_enable": true,
    "operation_type": "ADD_IP"
  },
  "path": {
    "access_policy_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace UpdateAccessPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
