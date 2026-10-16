# ListEnterpriseProject

This API is used to listing enterprise projects that can be managed by a user. The user can add resources to an enterprise project in the list.

- Service: EPS (EPS)
- API Version: v1
- Request: `GET /v1.0/enterprise-projects`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --id
    optional    string    query    Enterprise project ID. The value 0 indicates the default enterprise project.
  --limit
    optional    integer    query    The default number of records to be queried is 1000. The maximum value is 1000 and the minimum value is 1.
  --name
    optional    string    query    Enterprise project name. Fuzzy search is supported.
  --offset
    optional    integer    query    Index position. The query starts from the next data record specified by offset. The value must be a number and cannot be a negative number. The default value is 0.
  --sort_dir
    optional    string    query    Result sorting order. The default value is desc.
    . desc indicates the descending order.
    . asc indicates the ascending order.
  --sort_key
    optional    string    query    Keyword by which the results to return are sorted. Keywords such as updated_at are supported. By default, the keyword created_at is used.
  --status
    optional    integer    query    Enterprise project status.
    1 indicates Enabled. 2 indicates Disabled.
  --type
    optional    string    query    Specifies the project type to be queried.
    - prod: indicates a commercial project.
    - poc: indicates a test project.
```

## Examples

1. Run `hcloud EPS ListEnterpriseProject --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EPS ListEnterpriseProject --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "status": 1,
    "type": "value"
  }
}
```

```bash
hcloud EPS ListEnterpriseProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  enterprise_projects.[N].id
    string    Enterprise project ID.
  enterprise_projects.[N].name
    string    Enterprise project name.
  enterprise_projects.[N].description
    string    Enterprise project description.
  enterprise_projects.[N].status
    integer    Enterprise project status. 1: The enterprise project is enabled. 2: The enterprise project is disabled.
  enterprise_projects.[N].created_at
    string    Time (UTC) when the enterprise project was created. For example, 2018-05-18T06:49:06Z.
  enterprise_projects.[N].updated_at
    string    Time (UTC) when the enterprise project was modified. For example, 2018-05-28T02:21:36Z.
  enterprise_projects.[N].type
    string    Enterprise project type:
    - prod: indicates a commercial project.
    - poc: indicates a test project.
  enterprise_projects.[N].delete_flag
    boolean    Deletion flag. The value false means that the information is not deleted and the value true means that the information is deleted.
  total_count
    integer    Total number of enterprise projects.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enterprise_projects": [
    {
      "created_at": "2018-05-18T06:49:06Z",
      "delete_flag": false,
      "description": "hello world!",
      "id": "6fbcf2f3-3164-4d32-9a3e-a8886dc38c24",
      "name": "auto_test",
      "status": 1,
      "type": "prod",
      "updated_at": "2018-05-28T02:21:36Z"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
