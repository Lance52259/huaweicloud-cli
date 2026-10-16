# ListTableDefinition

This API is used to query table definition information.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/table-definition`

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
    required    string    query    Database name.
  --schema_name
    required    string    query    Schema name.
  --table_name
    required    string    query    Table name.
```

## Examples

1. Run `hcloud GaussDBforopenGauss ListTableDefinition --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListTableDefinition --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "database_name": "value",
    "schema_name": "value",
    "table_name": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ListTableDefinition --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  table_definition
    string    **Definition**:
    Database table definition information.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
"SET search_path = public;\\nCREATE TABLE sbtest178 (\\n    id integer NOT NULL,\\n    k integer DEFAULT 0 NOT NULL,\\n    c character(120) DEFAULT '::bpchar NOT NULL,\\n    pad character(60) DEFAULT '::bpchar NOT NULL\\n)\\nWITH (orientation=row, compression=no, storage_type=USTORE, segment=off)\\nDISTRIBUTE BY HASH(id)\\nTO GROUP group_version_20250429_155518_878976;\\nCREATE INDEX k_178 ON sbtest178 USING ubtree (k) WITH (storage_type=USTORE) TABLESPACE pg_default;\\nALTER TABLE sbtest178 ADD CONSTRAINT sbtest178_pkey PRIMARY KEY USING ubtree  (id) WITH (storage_type=USTORE);"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
