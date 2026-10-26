# BatchAddAccounts

This API is used to add accounts in batches.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/setting/account/accounts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --region
    optional    string    header    Region ID
  --enterprise_project_id
    optional    string    query    ID of the enterprise project that a server belongs.
    An enterprise project can be configured only after the enterprise project function is enabled.
    Enterprise project ID. The value **0** indicates the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you have only the permission on an enterprise project, you need to transfer the enterprise project ID to query the server in the enterprise project. Otherwise, an error is reported due to insufficient permission.
  --data_list.[N].account_id
    optional    string    body    Account ID.
  --data_list.[N].account_name
    optional    string    body    Account name.
  --data_list.[N].organization_id
    optional    string    body    Organization ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS BatchAddAccounts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS BatchAddAccounts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "data_list": [
      {
        "account_id": "value",
        "account_name": "value",
        "organization_id": "value"
      }
    ]
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS BatchAddAccounts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_all_legal_count
    boolean    Result of adding accounts in batches. Its value can be:
      - true: success
      - false: failure
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_all_legal_count": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
