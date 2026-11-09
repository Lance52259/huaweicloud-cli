# BatchDeleteApisV2



- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apic/instances/{{instance_id}}/apis/batch-delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --apis.[N]
    optional    array<string>    body    List of API IDs to delete in batches.
  --group_id
    optional    string    body    ID of the group to which the APIs you want to delete belong.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA BatchDeleteApisV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA BatchDeleteApisV2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apis": [
      {}
    ],
    "group_id": "string"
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
hcloud ROMA BatchDeleteApisV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  failure.api_id
    string    ID of an API that fails to be deleted.
  failure.api_name
    string    Name of the API that fails to be operated.
  failure.error_code
    string    Error code.
  failure.error_msg
    string    Error information generated after an operation fails.
  success_count
    integer    Number of APIs that have been successfully deleted in batches.
  total_count
    integer    Total number of APIs to delete in batches.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "failure": [
    {
      "api_id": "b20a5be94ded40cc8f2872ea3005cfb7",
      "error_code": "APIG.3002",
      "error_msg": "API b20a5be94ded40cc8f2872ea3005cfb7 does not exist"
    }
  ],
  "success_count": 1,
  "total_count": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value: parameter action should be \\\"delete\\\""
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist;id:f0fa1789-3b76-433b-a787-9892951c620ec"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
