# ListTrainingJobTags

This API is used to obtain the collection of tags used by all training jobs in a specified project. The tags are aggregated by key, and each key contains all distinct values.
This API applies to the following scenario: When you need to know all tag key-value pairs used by training jobs in the project for tag filtering, resource classification, or management, you can use this API to obtain the tag list. Before using this API, ensure that you have the permission to view tags. After the query is complete, the platform returns the aggregated result of all training job tags in the project, grouped by key. Each key lists all distinct values that have appeared for the key. If you do not have the operation permission, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/modelarts-training-job/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Definition**: Number of tag keys returned on each page.
    **Constraints**: N/A
    **Range**: 1 to 1000.
    **Default Value**: 1000.
  --offset
    optional    integer    query    **Definition**: Offset for pagination query.
    **Constraints**: N/A
    **Range**: Greater than or equal to 0.
    **Default Value**: 0.
```

## Examples

```bash
hcloud ModelArts ListTrainingJobTags --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    **Definition**: Tag key.
    **Range**: 1 to 128 characters. Letters, digits, Chinese characters, and special characters (_.:=+-@) are supported. The value cannot start with _sys_.
  tags.[N].values.[N]
    array<string>    **Definition**: List of all distinct values that have appeared for the key. The values have been deduplicated.
    **Range**: 0 to 255 characters. Letters, digits, Chinese characters, and special characters (_.:/=+-@) are supported.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "111",
      "values": [
        "v2",
        "v3"
      ]
    },
    {
      "key": "k2",
      "values": [
        "v2"
      ]
    },
    {
      "key": "test",
      "values": [
        "1122"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
