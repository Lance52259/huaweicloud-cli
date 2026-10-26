# ListInstanceLtCredentials

List long-term access credentials

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/long-term-credentials`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise Repository Instance ID
  --limit
    optional    integer    query    Number of results to return, default is 100, maximum is 100. **Note: offset and limit parameters must be used together.**
  --offset
    optional    integer    query    Starting index, default is 0. **Note: offset and limit parameters must be used together.**
  --self_only
    optional    boolean    query    If the value is false, users with the te_admin role can query all long-term login credentials of an instance. By default, these users can query only the long-term login credentials created by themselves.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ListInstanceLtCredentials --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListInstanceLtCredentials --skeleton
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
    "offset": 1,
    "self_only": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ListInstanceLtCredentials --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of long-term access credentials
  auth_tokens.[N].created_at
    string    Creation time
  auth_tokens.[N].enable
    boolean    Whether enabled
  auth_tokens.[N].expire_date
    string    Expiration time
  auth_tokens.[N].instance_id
    string    Instance ID
  auth_tokens.[N].name
    string    Access credential name
  auth_tokens.[N].token_id
    string    Access credential ID
  auth_tokens.[N].user_id
    string    Access credential username
  auth_tokens.[N].user_profile
    string    User credential information
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "auth_tokens": [
    {
      "created_at": "2021-03-16T03:05:41.863418Z",
      "enable": true,
      "expire_date": "2031-03-16T03:05:41.863418Z",
      "instance_id": "0241f1da-7cbb-11eb-8050-fa163ed64718",
      "name": "test2",
      "token_id": "7e1b2fbd-8604-11eb-bb8c-fa163ed64718",
      "user_id": "ff4f44473a1d4ab3847906410af2d152"
    },
    {
      "created_at": "2021-03-08T02:33:11.384714Z",
      "enable": true,
      "expire_date": "2031-03-08T02:33:11.384714Z",
      "instance_id": "0241f1da-7cbb-11eb-8050-fa163ed64718",
      "name": "test",
      "token_id": "a039c15d-7fb6-11eb-aefc-fa163ed64718",
      "user_id": "0b8d109de280d4841ff2c015890293e9"
    }
  ],
  "total": 2
}
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
