# BatchDeleteResourceTag

Batch Deleting Resource Tags

- Service: DBSS (DBSS)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    **Definition**:
    Resource ID. You can obtain the value from the resource_id field in the API for querying the instance list.
    **Constraints**
    N/A
    **Range**:
    The value is obtained by calling the API for querying the instance list. The value contains 32 to 64 characters.
    **Default Value**:
    N/A
  --resource_type
    required    string    path    **Definition**:
    Resource type.
    **Constraints**:
    N/A
    **Value range**:
     - auditInstance: audit
    **Default value**:
    N/A
  --sys_tags.[N].key
    optional    string    body    Key. It can contain a maximum of 128 characters.
  --sys_tags.[N].value
    optional    string    body    Value. Each value can contain a maximum of 255 characters.
  --tags.[N].key
    optional    string    body    Key. It can contain a maximum of 128 characters.
  --tags.[N].value
    optional    string    body    Value. Each value can contain a maximum of 255 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DBSS BatchDeleteResourceTag --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS BatchDeleteResourceTag --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "sys_tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DBSS BatchDeleteResourceTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 204) fields:

```text
  
    string    No content returned.
```

## Output Examples

### Successful response example (HTTP 204)

```json
"string"
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
