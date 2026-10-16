# ShowLineageBulk

bulk lineage

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/datamap/lineage/bulk`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance
    required    string    header    Instance id
  --limit
    optional    integer    query    limit, default value:100
  --offset
    optional    integer    query    offset, default value:0
```

## Examples

```bash
hcloud DataArtsStudio ShowLineageBulk --cli-profile=profileName --project_id=value --instance=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    number    node num
  data.[N].source_guid
    string    source guid
  data.[N].source_qualified_name
    string    source qualifiedName
  data.[N].source_type
    string    source type
  data.[N].source_db
    string    source databse
  data.[N].source_schema
    string    source schema
  data.[N].source_table
    string    source table
  data.[N].target_guid
    string    target guid
  data.[N].target_qualified_name
    string    target qualifiedName
  data.[N].target_type
    string    target type
  data.[N].target_db
    string    target database
  data.[N].target_schema
    string    target schema
  data.[N].target_table
    string    target table
  data.[N].node_guid
    string    node guid
  data.[N].node_name
    string    node name
  data.[N].node_type
    string    node type
  data.[N].node_qualified_name
    string    node qualifiedName
  data.[N].workspace_id
    string    workspace id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "node_guid": "460abeae-aad4-4456-8c35-5ec530506ae2",
      "node_name": "DLI_SQL_6038",
      "node_qualified_name": "19431260.32e27312-223e-4333-a231-333122123124@dlf_job.0833a5737480d53b2f25c010dc1a7b88-workspace-b88c445407b24283aa949f9833a38fd8",
      "node_type": "dli_sql_node",
      "source_db": "wk",
      "source_guid": "da431e05-804a-491f-945a-a29cfb77e635",
      "source_qualified_name": "wk.dli_01@dli.0833a5737480d53b2f25c010dc1a7b88-workspace-b88c445407b24283aa949f9833a38fd8",
      "source_schema": null,
      "source_table": "dli_01",
      "source_type": "dli_table_managed",
      "target_db": "wk",
      "target_guid": "f74609f6-8a65-492b-991c-ae39918c69ad",
      "target_qualified_name": "wk.dli_02@dli.0833a5737480d53b2f25c010dc1a7b88-workspace-b88c445407b24283aa949f9833a38fd8",
      "target_schema": null,
      "target_table": "dli_02",
      "target_type": "dli_table_managed",
      "workspace_id": "b88c445407b24283aa949f9833a38fd8"
    }
  ],
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
