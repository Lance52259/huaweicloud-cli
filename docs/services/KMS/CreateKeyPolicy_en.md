# CreateKeyPolicy

This API is used to create a key policy.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/key-policies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --keyspace_id
    required    string    body    **Definition**
    ID of the trusted key space to which the key policy belongs
    **Constraints**
    The value must match the regular expression **^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$**.
    **Range**
    N/A
    **Default Value**
    N/A
  --policy
    required    string    body    **Definition**
    Key policy
    **Constraints**
    The value must be a converted JSON string.
    **Range**
    N/A
    **Default Value**
    N/A
  --policy_name
    required    string    body    **Definition**
    Policy name
    **Constraints**
    The value must match the regular expression **^[a-zA-Z0-9:/_-]{1,255}$**.
    **Range**
    1-255
    **Default Value**
    N/A
  --description
    optional    string    body    **Definition**
    Key policy description
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud KMS CreateKeyPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS CreateKeyPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "keyspace_id": "9af20007-2435-4780-a2ee-e381b72d6bb8",
    "policy": "{ \t\"version\": \"v1.0\", \t\"allowed_access_point\": [ \t\t\"9af20007-2435-4780-a2ee-e381b72d6bb8\" \t], \t\"validity_period\": { \t\t\"start_time\": \"2026-05-25T20:00:49Z\", \t\t\"end_time\": \"2026-05-25T20:00:49Z\" \t} }",
    "policy_name": "first"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud KMS CreateKeyPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  policy_id
    string    **Definition**
    Key policy ID
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "policy_id": "84e49084-d68a-413b-ad5b-d191209d0fc0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
