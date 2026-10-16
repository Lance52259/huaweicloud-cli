# ListDatabases

This API is used to query details about database.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/databases`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
  --limit
    optional    integer    query    Specifies the upper limit of the number of queried records.
    The value ranges from 1 to 100. If this parameter is not transferred, the first 100 DB instances are queried by default.
  --offset
    optional    integer    query    Specifies the index position.
    The value must be greater than or equal to 0. If this parameter is not transferred, the value is 0 by default.
```

## Examples

```bash
hcloud DDS ListDatabases --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  databases.[N].name
    string    Database name, which is not displayed in the config admin database.
  databases.[N].data_size
    string    Database storage size, in GB, with two decimal places. Storage size: size of the physical space occupied by the disk, including data files, log files, and index files.
  databases.[N].storage_size
    string    Logical size of the database, in GB, with two decimal places. Logical size refers to the size of data stored in the database, excluding the size of indexes and logs.
  databases.[N].collection_num
    integer    Number of collections in the database.
  total_count
    integer    Total number of database lists.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "application/json": {
    "databases": [
      {
        "collection_num": 5,
        "data_size": [
          3593
        ],
        "name": [
          "dds-test"
        ],
        "storage_size": [
          256
        ]
      }
    ],
    "total_count": 1
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
