# ModifyDbUserPrivilege

This API is used to change permissions for a GeminiDB Redis database account.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/redis/instances/{{instance_id}}/db-users/privilege`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --users.[N].databases.[N]
    optional    array<string>    body    All databases that the account has access permissions for.
    If this parameter is not transferred, the databases remain unchanged.
  --users.[N].name
    optional    string    body    Account name.
  --users.[N].privilege
    optional    string    body    Account permissions.
    - ReadOnly, indicating that the account has read-only permissions.
    - ReadWrite, indicating that the account has read and write permissions.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ModifyDbUserPrivilege --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ModifyDbUserPrivilege --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "users": [
      {
        "databases": [
          {}
        ],
        "name": "value",
        "privilege": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL ModifyDbUserPrivilege --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "f85104b5-4a9c-4e0f-9505-fc5409d8f7ae"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
