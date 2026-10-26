# ListInstanceRegistries

Get List of Target Repositories for Image Synchronization

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/registries`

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
    optional    integer    query    Number of results to return, default is 10, maximum is 100. **Note: offset and limit parameters must be used together, offset must be 0 or a multiple of limit.**
  --name
    optional    string    query    Name, fuzzy query
  --offset
    optional    integer    query    Starting index, default value is 0. **Note: offset and limit parameters must be used together, offset must be 0 or a multiple of limit.**
  --order_column
    optional    string    query    Sorting field, supports created_at, updated_at, name, default is created_at
  --order_type
    optional    string    query    Sorting method, supports desc, asc, default desc; Note: order_type needs to be used with order_column
  --type
    optional    string    query    Repository type
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ListInstanceRegistries --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListInstanceRegistries --skeleton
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
    "offset": 1,
    "order_column": "value",
    "order_type": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ListInstanceRegistries --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  registries.[N].id
    integer    Repository ID
  registries.[N].name
    string    Repository name
  registries.[N].description
    string    Repository description
  registries.[N].region_id
    string    Region ID
  registries.[N].instance_id
    string    Instance ID
  registries.[N].type
    string    Repository type
  registries.[N].url
    string    Repository URL
  registries.[N].credential.type
    string    Authentication method, currently supports basic
  registries.[N].credential.access_key
    string    Access ID
  registries.[N].credential.access_secret
    string    Access password
  registries.[N].insecure
    boolean    Whether to verify the remote certificate
  registries.[N].status
    string    Repository status, healthy or unhealthy
  registries.[N].created_at
    string    Creation time
  registries.[N].updated_at
    string    Update time
  total
    integer    Total number of synchronization repositories
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "registries": [
    {
      "created_at": "2021-02-05T09:31:00.298426Z",
      "credential": {
        "access_key": "cn-cmcc1@R5172VW6FEW6MZFP2W1S",
        "access_secret": "",
        "type": "basic"
      },
      "description": "",
      "id": 24,
      "insecure": true,
      "instance_id": "",
      "name": "test-swr",
      "region_id": "",
      "status": "healthy",
      "type": "huawei-SWR",
      "updated_at": "2021-02-19T12:19:51.912632Z",
      "url": "https://10.185.79.188"
    }
  ],
  "total": 1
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
