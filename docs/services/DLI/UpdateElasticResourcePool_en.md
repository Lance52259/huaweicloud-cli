# UpdateElasticResourcePool

This API is used to modify elastic resource pool information.

- Service: DLI (DLI)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/elastic-resource-pools/{{elastic_resource_pool_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --elastic_resource_pool_name
    required    string    path    Name of the elastic resource pool.
  --description
    optional    string    body    Description. The value can contain a maximum of 256 characters.
  --max_cu
    optional    integer    body    The value of max_cu is greater than or equal to the maximum CU of any queue in the elastic resource pool. The minimum value of an elastic resource pool of the standard edition is 64, and the maximum value is 32000 . The minimum value of an elastic resource pool of the basic edition is 16 and the maximum value is 64.
  --min_cu
    optional    integer    body    min_cu is greater than or equal to the sum of the minimum CUs of all queues in the elastic resource pool and less than or equal to max_cu. The minimum value of an elastic resource pool of the standard edition is 64, and the maximum value is 32000 . The minimum value of an elastic resource pool of the basic edition is 16 and the maximum value is 64.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI UpdateElasticResourcePool --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI UpdateElasticResourcePool --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "max_cu": 0,
    "min_cu": 0
  },
  "path": {
    "elastic_resource_pool_name": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI UpdateElasticResourcePool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": ""
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.0001",
  "error_msg": "Bad Request"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "DLI.0003",
  "error_msg": "Forbidden"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "DLI.0002",
  "error_msg": "Not Found"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DLI.0999",
  "error_msg": "Internal Server Error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
