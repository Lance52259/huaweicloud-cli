# DownloadKie

This API is used to export kie configurations.

- Service: CSE (CSE)
- API Version: v1
- Request: `POST /v1/{{project_id}}/kie/download`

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
  --label
    optional    string    query    Exports data filtered by label. The format is {Label key}:{Label value}.
  --match
    optional    string    query    Matching option of the filtered items. Value exact indicates exact matching, including the same number of labels. If the value is null, inclusive matching is used.
  --ids.[N]
    required    array<string>    body    Set of configuration IDs
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSE DownloadKie --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSE DownloadKie --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "label": "value",
    "match": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSE DownloadKie --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  metadata.version
    string    Version number.
  metadata.annotations
    object    Other information about the exported file.
  data.[N].id
    string    Id of a configuration item.
  data.[N].key
    string    Key of a configuration item.
  data.[N].labels
    object    Label of a configuration item.
  data.[N].value
    string    Value of a configuration item.
  data.[N].value_type
    string    Type of a configuration item value.
  data.[N].status
    string    Status of a configuration item.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "id": "46f9ae5f0d36c438d5d70392b42a2a1072879e8f7e373af4c021d1155bb5c4ac",
      "key": "string",
      "labels": {
        "key": "value"
      },
      "status": "enabled",
      "value": "string",
      "value_type": "text"
    }
  ],
  "metadata": {
    "annotations": {},
    "version": "1.0.0"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
