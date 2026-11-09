# ShowSubResourceInstancesCount

Search sub-resource count by tags

- Service: SWR (SWR)
- API Version: v2
- Request: `POST /v2/{{project_id}}/{{resource_type}}/{{resource_id}}/{{sub_resource_type}}/resource-instances/count`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    Resource ID
  --resource_type
    required    string    path    Resource type, supported resource types: instances
  --sub_resource_type
    required    string    path    Sub-resource type, supported sub-resource types: namespaces
  --tags.[N].key
    optional    string    body    Tag key, up to 128 Unicode characters. Cannot be empty.
  --tags.[N].values.[N]
    optional    array<string>    body    Tag value list, each value up to 255 Unicode characters. Leading and trailing spaces are trimmed. If values are empty, it means any value. Values are combined with OR logic.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ShowSubResourceInstancesCount --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ShowSubResourceInstancesCount --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value",
    "sub_resource_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ShowSubResourceInstancesCount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of resource instances
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 1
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
