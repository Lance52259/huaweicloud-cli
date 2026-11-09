# CreateReport

Generate a report immediately.

- Service: DBSS (DBSS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/audit/{{instance_id}}/reports/create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. The value can be obtained from the ID field of the API for querying the instance list.
    **Constraints**
    N/A
    **Range**
    The value is determined by the value of the API for querying the instance list. The value contains 32 to 64 characters.
    **Default Value**
    N/A
  --end_time
    required    string    body    End time
  --start_time
    required    string    body    Start time
  --template_id
    required    string    body    Template ID
  --db_ids
    optional    string    body    Database ID list. Use commas (,) to separate multiple IDs.
  --end_date
    optional    string    body    End date.
  --start_date
    optional    string    body    Start Date
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DBSS CreateReport --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS CreateReport --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "db_ids": "A9NHeJgB9zc2zyuRFZHS",
    "end_date": "string",
    "end_time": "2025-08-06 00:47:43",
    "start_date": "string",
    "start_time": "2025-08-05 16:00:00",
    "template_id": "t8g7LJgBTpKZyZbbeTgS"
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
hcloud DBSS CreateReport --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    Operation result.
    - **success**
    - **failed**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "success"
}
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
### Error response example (HTTP 401)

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
