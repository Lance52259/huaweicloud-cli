# ListSmallVersion

Querying the Minor Version Number

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/datastores/{{database_name}}/small-version`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --database_name
    required    string    path    Database engine name.
    Value range:
    The supported engines are as follows, case-insensitive:
    PostgreSQL
  --version
    required    string    query    Database version number. (Minor version number can be entered)
  --limit
    optional    integer    query    Parameter Explanation:
    Number of query records.
    Constraints:Not applicable.
    Value Range:Default is 100, cannot be negative, minimum value is 1, maximum value is 100.
    Default Value:100
  --offset
    optional    integer    query    Parameter Explanation: 
    Index position, offset. Query starts from the data offset by offset entries from the first data entry.
    Constraint Limitation: Must be a number, cannot be negative.
    Value Range: Integer greater than or equal to 0.
    Default Value: 0
```

## Examples

1. Run `hcloud RDS ListSmallVersion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListSmallVersion --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "database_name": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "version": "value"
  }
}
```

```bash
hcloud RDS ListSmallVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Parameter Explanation:
    Total number of queries.
  data_stores
    array    Parameter Explanation:
    List of database version information.
  data_stores.favored
    boolean    Parameter Explanation:
    Whether it is the preferred version.
  data_stores.id
    string    Parameter Explanation:
    Database version ID, this field will not have duplicates.
  data_stores.name
    string    Parameter Explanation:
    Database version number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "data_stores": [
    {
      "favored": true,
      "id": "string",
      "name": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
