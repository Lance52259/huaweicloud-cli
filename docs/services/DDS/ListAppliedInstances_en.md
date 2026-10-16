# ListAppliedInstances

This API is used to query DB instances to which a specified parameter template can be applied.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/configurations/{{config_id}}/applicable-instances`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --config_id
    required    string    path    **Definition**
    Parameter template ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records to be queried.
    **Constraints**
    The value must be a positive integer.
    **Range**
    1 to 100
    **Default Value**
    100
  --offset
    optional    integer    query    **Definition**
    Index offset.
    **Constraints**
    The value must be an integer.
    **Range**
    ≥ 0
    **Default Value**
    0: The query starts from the first data record.
```

## Examples

```bash
hcloud DDS ListAppliedInstances --cli-profile=profileName --project_id=value --config_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].instance_id
    string    **Definition**
    DB instance ID.
    **Range**
    N/A
  instances.[N].instance_name
    string    **Definition**
    DB instance name.
    **Range**
    N/A
  instances.[N].entities.[N].entity_id
    string    **Definition**
    Group ID or node ID.
    **Range**
    N/A
  instances.[N].entities.[N].entity_name
    string    **Definition**
    Group name or node name.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  instances:[\n    {\n      \"instance_id\": \"1967d9d9d6ef4c5ea38bd5a754f5737ein02\",\n      \"instance_name\": \"dds-5425\",\n      \"entities\": [\n        {\n          \"entity_id\": \"36457a9af7c7486a882727d205ef37afgr02\",\n          \"entity_name\": \"shard_1\"\n        },\n        {\n          \"entity_id\": \"a36651f1807f40be891db839e8bbe9e7gr02\",\n          \"entity_name\": \"shard_2\"\n        }\n      ]\n    },\n    {\n      \"instance_id\": \"4809355b9836467c8749610089b1ef3bin02\",\n      \"instance_name\": \"dds-9d67\",\n      \"entities\": [\n        {\n          \"entity_id\": \"08e61e50220c49728eb49dbb092d6ec4gr02\",\n          \"entity_name\": \"shard_2\"\n        },\n        {\n          \"entity_id\": \"24d58cd41c20486e9745e7f5b424e641gr02\",\n          \"entity_name\": \"shard_3\"\n        },\n        {\n          \"entity_id\": \"602807fcb2b24e38952347e030ec4a61gr02\",\n          \"entity_name\": \"shard_1\"\n        }\n      ]\n    }\n  ]\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
