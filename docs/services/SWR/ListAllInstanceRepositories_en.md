# ListAllInstanceRepositories

Retrieve the list of all enterprise repository instances under the current project.

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/repositories`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of entries, used for pagination queries. Default value is 100, maximum value is 100.
  --marker
    optional    string    query    Query marker for pagination. Use the value of next_marker returned from the previous API call. The default value queries from the first data record. **Note: The marker and limit parameters must be used together.**
  --name
    optional    string    query    repository name
```

## Examples

```bash
hcloud SWR ListAllInstanceRepositories --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  page_info.next_marker
    string    The starting marker for the next pagination query. If this value is not returned, it indicates that all data has been queried.
  repositories.[N]
    array<string>    repository list
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "repositories": [
    {
      "artifact_count": 12,
      "created_at": "2020-09-19T01:39:58.326Z",
      "description": "test",
      "id": 158,
      "instance_id": "xx-xx-xx-xx",
      "instance_name": "test",
      "name": "ccccc/test",
      "namespace_id": 36,
      "pull_count": 12,
      "tag_count": 1,
      "updated_at": "2020-10-27T07:28:04.051Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
