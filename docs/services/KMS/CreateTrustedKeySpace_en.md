# CreateTrustedKeySpace

This API is used to create a key space.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/key-spaces`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --keyspace_name
    required    string    body    **Definition**
    Key space name.
    **Constraints**
    N/A
    **Range**
    1-255
    **Default Value**
    N/A
  --description
    optional    string    body    **Definition**
    Key space description.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --keystore_id
    optional    string    body    **Definition**
    ID of the keystore associated with the key space. This parameter is mandatory when **type** is set to **2** or **3**. The associated keystore ID must match the type.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --type
    optional    string    body    **Definition**
    Key space type.
    **Constraints**
    N/A
    **Range**
    - **1**: default key space
    - **2**: DHSM key space
    - **3**: key space for storing external keys
    **Default Value**
    **1**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud KMS CreateTrustedKeySpace --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS CreateTrustedKeySpace --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "keyspace_name": "string",
    "keystore_id": "string",
    "type": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud KMS CreateTrustedKeySpace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  keyspace_id
    string    **Definition**
    ID of the created key space.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "keyspace_id": "9af20007-2435-4780-a2ee-e381b72d6bb8"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
