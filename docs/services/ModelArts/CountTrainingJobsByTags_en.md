# CountTrainingJobsByTags

This API is used to query the total number of training jobs that meet the specified conditions in the current project based on tags and other conditions.
This API applies to the following scenario: When you need to count the number of training jobs by tag key-value pairs or resource names, you can use this API. Before using this API, ensure that you have logged in and have the permission to view training job tags. After the query is complete, the platform returns the total number of training jobs that meet the conditions. If you do not have the operation permission, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/modelarts-training-job/resource-instances/count`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Definition**: Number of returned data entries.
    **Constraints**: N/A
    **Range**: 1 to 1000.
    **Default Value**: 1000.
  --offset
    optional    integer    query    **Definition**: Offset, which indicates the start position of the query.
    **Constraints**: N/A
    **Range**: Greater than or equal to 0.
    **Default Value**: 0.
  --matches.[N].key
    optional    string    body    **Definition**: Match field name.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --matches.[N].value
    optional    string    body    **Definition**: Match value.
    **Constraints**: N/A
    **Range**: 1 to 255 characters.
    **Default Value**: N/A
  --tags.[N].key
    optional    string    body    **Definition**: Tag key.
    **Constraints**: N/A
    **Range**: 1 to 128 characters.
    **Default Value**: N/A
  --tags.[N].values.[N]
    optional    array<string>    body    **Definition**: Tag value list.
    **Constraints**: A maximum of 10 tag values are supported. Each tag value can contain 0 to 255 characters.
    **Range**: N/A
    **Default Value**: N/A
  --without_any_tag
    optional    boolean    body    **Definition**: Whether to query training jobs without any tags.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: false.
  --workspace_id
    optional    string    body    **Definition**: Workspace ID.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts CountTrainingJobsByTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CountTrainingJobsByTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "matches": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true,
    "workspace_id": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts CountTrainingJobsByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    **Definition**: Total number of training jobs that meet the conditions.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 100
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "ModelArts.2755",
  "error_msg": "limit should be a num between 1~1000.",
  "error_solution": "Check whether the request parameters are valid."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
