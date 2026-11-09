# ValidateRomaApp

This API is used to check whether an application that meets a given condition exists.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/validate-apps`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --id
    optional    string    query    Application ID.
  --key
    optional    string    query    Application key.
  --name
    optional    string    query    Application name. Fuzzy match by application name is not supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ValidateRomaApp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ValidateRomaApp --skeleton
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
    "id": "value",
    "key": "value",
    "name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ValidateRomaApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Application ID.
  name
    string    Application name.
     - Characters allowed: letters, digits, hyphens (-), underscores (_), periods (.), spaces, and parentheses.
     - Constraints: The value must be unique in an instance.
  remark
    string    Application description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "b2e6b145-4f3f-4a80-aa45-f4b8029f95a3",
  "name": "MyApp",
  "remark": ""
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "ROMA.00000101",
  "error_details": "some error details here",
  "error_msg": "error summary",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ROMA.00000101",
  "error_details": "some error details here",
  "error_msg": "error summary",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
