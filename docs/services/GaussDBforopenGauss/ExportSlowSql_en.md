# ExportSlowSql

This API is used to export table information.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/table-volume/export`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --database_name
    required    string    body    **Definition**:
    Database name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --schema_names.[N]
    required    array<string>    body    **Definition**:
    Schema name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --sort_key
    optional    string    body    **Definition**:
    Sorting field.
    **Constraints**:
    N/A
    **Range**:
    - table_size：table size.
    - id：table ID.
    - table_name：table name.
    - table_owner：name of the user that the table belongs to.
    - database_name：database name.
    - schema_name：schema name.
    - is_part_type：whether the table or index has the property of a partitioned table.
    - is_hash_cluster_key：whether the table contains a hash-partitioned column.
    - tuples：number of rows in the table.
    - create_time：creation time.
    - update_time：modification time.
    - average_size：average table size (total table size divided by the number of DNs), which is the ideal size of tables distributed on each DN.
    - max_ratio：ratio of the maximum table size on a single DN to the total table size.
    - min_ratio：ratio of the minimum table size on a single DN to the total table size.
    - skew_size：table skew rate (the maximum table size on a single DN minus the minimum table size on a singleDN).
    - skew_ratio：table skew rate (skew size divided by total table size).
    - skew_stddev：standard deviation of table distribution (For two tables of the same size, a larger deviationindicates a more severe skew.).
    
    **Default Value**
    N/A
  --sort_order
    optional    string    body    **Definition**
    Sorting method.
    **Constraints**:
    N/A
    **Range**
    - ASC：descending order.
    - DESC：ascending order.
    
    **Default Value**
    ASC
  --table_name
    optional    string    body    **Definition**:
    Table name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --user_name
    optional    string    body    **Definition**:
    Username of a table.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. Run `hcloud GaussDBforopenGauss ExportSlowSql --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ExportSlowSql --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "database_name": "value",
    "schema_names": [
      {}
    ],
    "sort_key": "value",
    "sort_order": "value",
    "table_name": "value",
    "user_name": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ExportSlowSql --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
