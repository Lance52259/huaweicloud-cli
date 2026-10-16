# ListSecretVersions

This API is used to query the version list of a specified secret.

- Service: CSMS (CSMS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/secrets/{{secret_name}}/versions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --secret_name
    required    string    path    Secret name
  --limit
    optional    integer    query    Specifies the number of items displayed per page. The default value is 50.
  --marker
    optional    string    query    Pagination parameter. The value is the version number of the last record on the previous page.
```

## Examples

```bash
hcloud CSMS ListSecretVersions --cli-profile=profileName --project_id=value --secret_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  version_metadatas.[N].id
    string    Secret version ID, which is unique under a secret object.
  version_metadatas.[N].create_time
    integer    Time when a secret version was created. The timestamp indicates the total seconds since January 1, 1970.
  version_metadatas.[N].expire_time
    integer    Expiration time of the secret version. The value is a timestamp, that is, the total number of seconds from January 1, 1970 to the time. When the secret subscribes to the version expiration event type, the validity period is determined based on this parameter. This parameter is left blank by default.
  version_metadatas.[N].kms_key_id
    string    ID of the KMS CMK used to encrypt a secret version value.
  version_metadatas.[N].secret_name
    string    Secret name
  version_metadatas.[N].version_stages.[N]
    array<string>    Version status added to a secret version when the version is stored.
  page_info.next_marker
    string    Query address of the next page (name of the secret at the end of the current page, name of the secret at the start of the next page).
  page_info.previous_marker
    string    Name of the start secret on the current page and name of the end secret on the previous page.
  page_info.current_count
    integer    Number of records returned on this page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 10,
    "next_marker": "v10",
    "previous_marker": "v1"
  },
  "version_metadatas": [
    {
      "create_time": 1581507580000,
      "id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e",
      "kms_key_id": "b168fe00ff56492495a7d22974df2d0b",
      "secret_name": "secret-name-demo",
      "version_stages": [
        "pending",
        "used"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
