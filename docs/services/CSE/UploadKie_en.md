# UploadKie

This API is used to import kie configurations.

- Service: CSE (CSE)
- API Version: v1
- Request: `POST /v1/{{project_id}}/kie/file`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --x-engine-id
    required    string    header    ID of an exclusive microservice engine.
  --X-Enterprise-Project-ID
    optional    string    header    Enterprise project ID. Default enterprise project: default. Default ID: 0.
  --override
    required    string    query    Overwrite policy. Value: force (duplicate keys are overwritten), abort (if duplicate keys are found, the import stops.), or skip (duplicate keys are skipped).
  --label
    optional    string    query    To import a specified label, enter a value in the format of {Label key}:{Label value}. If this parameter is empty, the label of the body is imported.
  --upload_file
    required    file    formData    Contents in the file must be in key-value pairs, for example, {"data":[{"key1":"value1","key2":"value2"}]}}.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSE UploadKie --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSE UploadKie --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "formData": {
    "upload_file": "path/to/file"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "label": "value",
    "override": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSE UploadKie --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  success.[N].id
    string    ID of a configuration item.
  success.[N].key
    string    Key of a configuration item.
  success.[N].labels
    object    Label of a configuration item.
  success.[N].value
    string    Value of a configuration item.
  success.[N].value_type
    string    Type of a configuration item value.
  success.[N].status
    string    Status of a configuration item.
  success.[N].create_time
    integer    Creation time.
  success.[N].update_time
    integer    Update time.
  success.[N].create_revision
    integer    Create revision.
  success.[N].update_revision
    integer    Update revision.
  failure.[N].key
    string    Key of a configuration item.
  failure.[N].labels
    object    Label of a configuration item.
  failure.[N].error_code
    string    Error code displayed for an import failure.
  failure.[N].error_message
    string    Import failure cause.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "failure": [
    {
      "error_code": "4xxxxx",
      "error_message": "Invalid parameters",
      "key": "string",
      "labels": {
        "key": "value"
      }
    }
  ],
  "success": [
    {
      "create_revision": 13,
      "create_time": 1623139038,
      "id": "8a9e6a5d-8d65-48fb-a40c-5150c8479da8",
      "key": "string",
      "labels": {
        "key": "value"
      },
      "status": "enabled",
      "update_revision": 13,
      "update_time": 1623139038,
      "value": "string",
      "value_type": "text"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
