# ListMetadatas2

Query the metadata list.

- Service: GES (GES)
- API Version: v2
- Request: `GET /v2/{{project_id}}/graphs/metadatas`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Maximum number of resources displayed on a single page. The default value is 10.
  --offset
    optional    integer    query    Start position of the request. The default value is 0.
```

## Examples

```bash
hcloud GES ListMetadatas2/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  schema_count
    integer    Number of returned metadata files. This parameter is left blank if the request fails.
  schema_list.[N].id
    string    Metadata ID
  schema_list.[N].name
    string    Metadata name
  schema_list.[N].start_time
    string    Metadata creation time
  schema_list.[N].last_update_time
    string    Last update time of the metadata
  schema_list.[N].encrypted
    boolean    Whether metadata is encrypted
  schema_list.[N].master_key_name
    string    Key name
  schema_list.[N].master_key_id
    string    key ID
  schema_list.[N].description
    string    Metadata description
  schema_list.[N].metadata_path
    string    Metadata path
  schema_list.[N].status
    string    Whether the metadata is available
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "schema_count": 2,
  "schema_list": [
    {
      "description": "xxxxx",
      "encrypted": true,
      "id": "6634c50e-13aa-4395-8088-6b327f7da694",
      "last_update_time": "2022-01-21T10:13:31",
      "master_key_id": "106be30a-733d-45d0-84f3-1c5439381313",
      "master_key_name": "Autouse_No_Delete",
      "metadata_path": "devdata/schema_748e.xml",
      "name": "schema_748e",
      "start_time": "2022-01-21T10:13:31",
      "status": "200"
    },
    {
      "encrypted": false,
      "id": "6b74069d-3cf3-4cc0-9118-2478e23b87aa",
      "last_update_time": "2022-11-16T08:18:32",
      "metadata_path": "devdata/unionsdk/unionsdk_schema.xml",
      "name": "unionsdk_schema",
      "start_time": "2022-04-12T03:15:17",
      "status": "200"
    }
  ]
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "GES.7006",
  "error_msg": "The underlying graph engine has internal error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
