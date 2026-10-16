# ListAliases

Obtain all aliases associated to a key.

- Service: KMS (KMS)
- API Version: v2
- Request: `GET /v1.0/{{project_id}}/kms/aliases`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key_id
    optional    string    query    Key ID
  --limit
    optional    string    query    Specify the number of returned records.
  --marker
    optional    string    query    The starting location in a pagination query
```

## Examples

```bash
hcloud KMS ListAliases --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].aliases.[N].domain_id
    string    Account ID
  [N].aliases.[N].key_id
    string    Key ID
  [N].aliases.[N].alias
    string    Alias
  [N].aliases.[N].alias_urn
    string    Alias resource locater
  [N].aliases.[N].create_time
    string    Creation time
  [N].aliases.[N].update_time
    string    Update time
  [N].page_info.next_marker
    string    Flag of the next page
  [N].page_info.current_count
    integer    Number of returned items on this page
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "aliases": [
    {
      "alias": "kms-1234",
      "alias_urn": "kms:cn-north-7:3bab8e245e854f68af5967c00dd43127:alias:kms-1234",
      "create_time": "2024-04-01T00:00:00Z",
      "domain_id": "3bab8e245e854f68af5967c00dd43127",
      "key_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e",
      "update_time": "2024-04-01T00:00:00Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": ""
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
