# ListDbUsers

This API is used to obtain the GeminiDB Redis database account list.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/redis/instances/{{instance_id}}/db-users`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --limit
    optional    integer    query    Maximum records to be queried.
    - The value ranges from 1 to 100.
    - If this parameter is not transferred, the first 100 records are queried by default.
  --name
    optional    string    query    Database account name. If this parameter is transferred, information about a specified account is queried. Otherwise, information about all database accounts is returned.
  --offset
    optional    integer    query    Index offset.
    - The query starts from the next piece of data indexed by this parameter. The value is 0 by default.
    - The value must be a positive integer.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ListDbUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ListDbUsers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL ListDbUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of records.
  users.[N].databases.[N]
    array<string>    All databases that the account has access permissions for.
  users.[N].name
    string    Account name.
  users.[N].privilege
    string    Account permissions.
    - ReadOnly, indicating that the account has read-only permissions.
    - ReadWrite, indicating that the account has read and write permissions.
  users.[N].type
    string    Account type.
    - rwuser, indicating that the account is an administrator account.
    - acluser, indicating that the account is a common account.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 2,
  "users": [
    {
      "databases": [
        "1",
        "2"
      ],
      "name": "db_user1",
      "privilege": "ReadWrite",
      "type": "rwuser"
    },
    {
      "databases": [
        "1",
        "2"
      ],
      "name": "db_user2",
      "privilege": "ReadWrite",
      "type": "acluser"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
