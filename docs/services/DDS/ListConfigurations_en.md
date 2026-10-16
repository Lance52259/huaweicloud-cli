# ListConfigurations

This API is used to obtain parameter templates, including all databases' default parameter templates and user-created parameter templates.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/configurations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    **1** to **100**
    **Default Value**
    **100**
  --offset
    optional    integer    query    **Definition**
    The index position.
    **Constraints**
    The value must be a number.
    **Range**
    The value cannot be a negative number.
    **Default Value**
    **0**: The query starts from the first data record.
```

## Examples

```bash
hcloud DDS ListConfigurations --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    **Definition**
    The total number of queried records.
    **Range**
    N/A
  configurations.[N].id
    string    **Definition**
    Parameter template ID.
    **Range**
    N/A
  configurations.[N].name
    string    **Definition**
    Parameter template name.
    **Range**
    N/A
  configurations.[N].description
    string    **Definition**
    Parameter template description.
    **Range**
    N/A
  configurations.[N].datastore_version
    string    **Definition**
    Database version.
    **Range**
    N/A
  configurations.[N].datastore_name
    string    **Definition**
    Database type.
    **Range**
    N/A
  configurations.[N].node_type
    string    **Definition**
    Node type of the parameter template.
    **Range**
    - **mongos**: the mongos node type.
    - **shard**: the shard node type.
    - **config**: the config node type.
    - **replica**: the replica set type.
    - **readonly**: the read replica type of a replica set instance.
    - **shard_readonly**: the read replica type of a cluster instance.
    - **single**: the single node type.
  configurations.[N].created
    string    **Definition**
    Creation time in the "yyyy-MM-ddTHH:mm:ssZ" format.
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset.
    **Range**
    N/A
  configurations.[N].updated
    string    **Definition**
    Update time in the "yyyy-MM-ddTHH:mm:ssZ" format.
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset.
    **Range**
    N/A
  configurations.[N].user_defined
    boolean    **Definition**
    Indicates whether the parameter template is created by users.
    **Range**
    - false: The parameter template is a default parameter template.
    - true: The parameter template is a custom template.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configurations": [
    {
      "created": "2017-01-01T10:00:00",
      "datastore_name": "mongos",
      "datastore_version": "4.0",
      "description": "",
      "id": "07fc12a8e0e94df7a3fcf53d0b5e1605pr01",
      "name": "test1",
      "node_type": "single",
      "updated": "2017-01-01T10:00:00",
      "user_defined": true
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
