# ExportConsistencyResults

This API is used to export consistency verification results in batches.

- Service: SMS (SMS)
- API Version: v3
- Request: `POST /v3/tasks/consistency-results/export`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    The preferred language. Select English.
  --task_info.[N].source_id
    optional    string    body    The source server ID.
  --task_info.[N].source_name
    optional    string    body    The source server name.
  --task_info.[N].task_id
    optional    string    body    The task ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMS ExportConsistencyResults --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMS ExportConsistencyResults --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "task_info": [
      {
        "source_id": "string",
        "source_name": "string",
        "task_id": "string"
      }
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMS ExportConsistencyResults --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
        OK
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "SMS.9004",
      "error_msg": "You do not have permission to perform action XXX on resource XXX."
    }
  ],
  "encoded_authorization_message": "XXXXXX",
  "error_code": "SMS.9004",
  "error_msg": "The current account does not have the permission to execute policy. You do not have permission to perform action XXX on resource XXX.",
  "error_param": [
    "You do not have permission to perform action XXX on resource XXX."
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
