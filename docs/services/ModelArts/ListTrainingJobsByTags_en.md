# ListTrainingJobsByTags

This API is used to filter training job resources that meet the specified conditions in the project by tags, resource names, and other conditions, and returns the tag information of each job.
This API applies to the following scenario: When you need to filter training jobs by tag or resource name for resource classification management or batch operations, you can use this API to obtain the list of job resources that meet the conditions. Before using this API, ensure that you have the permission to view tags. After the query is complete, the platform returns the list of job resources that meet the conditions and the total number. If the tag format is invalid, the tag key is duplicated, or you do not have the operation permission, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/modelarts-training-job/resource-instances/filter`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Definition**: Number of resources returned on each page.
    **Constraints**: N/A
    **Range**: 1 to 1000.
    **Default Value**: 1000.
  --offset
    optional    integer    query    **Definition**: Offset for pagination query.
    **Constraints**: N/A
    **Range**: Greater than or equal to 0.
    **Default Value**: 0.
  --matches.[N].key
    optional    string    body    **Definition**: Search field name.
    **Range**: resource_name.
  --matches.[N].value
    optional    string    body    **Definition**: Search keyword, which is used for fuzzy match by resource name.
    **Range**: 1 to 255 characters.
  --tags.[N].key
    optional    string    body    **Definition**: Tag key.
    **Range**: 1 to 128 characters. Letters, digits, Chinese characters, and special characters (_.:=+-@) are supported. The value cannot start with _sys_.
  --tags.[N].values.[N]
    optional    array<string>    body    **Definition**: Value list of the key. Multiple values are in OR relationship.
    **Constraints**: The values of the same key cannot be duplicated. A maximum of 10 values are supported.
    **Range**: 0 to 255 characters. Letters, digits, Chinese characters, and special characters (_.:/=+-@) are supported.
  --without_any_tag
    optional    boolean    body    **Definition**: Whether to query jobs without any tags.
    **Constraints**: If this parameter is set to true, the tags filter condition is ignored.
    **Range**:
    - true: query only jobs without tags
    - false: filter by the tags condition
    **Default Value**: false.
  --workspace_id
    optional    string    body    **Definition**: Workspace ID. If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListTrainingJobsByTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListTrainingJobsByTags --skeleton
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
hcloud ModelArts ListTrainingJobsByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_detail
    object    **Definition**: Resource details. Currently, this is an empty object.
    **Range**: N/A
  resources.[N].workspace_id
    string    **Definition**: Workspace ID.
    **Range**: N/A
  resources.[N].resource_id
    string    **Definition**: Training job ID.
    **Range**: N/A
  resources.[N].resource_name
    string    **Definition**: Training job name.
    **Range**: N/A
  resources.[N].tags.[N].key
    string    **Definition**: Key of a TMS tag.
    **Range**: N/A
  resources.[N].tags.[N].value
    string    **Definition**: Value of a TMS tag.
    **Range**: N/A
  total_count
    integer    **Definition**: Total number of training jobs that meet the conditions.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "resource_detail": {},
      "resource_id": "3faf5c03-aaa1-4cbe-879d-24b05d997347",
      "resource_name": "trainjob--py14-108",
      "tags": [
        {
          "key": "test",
          "value": "1122"
        },
        {
          "key": "k2",
          "value": "v2"
        }
      ],
      "workspace_id": "0"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
