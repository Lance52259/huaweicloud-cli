# ListKeyPolicy

This API is used to obtain the key policy list.

- Service: KMS (KMS)
- API Version: v2
- Request: `GET /v1.0/{{project_id}}/kms/key-policies`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --keyspace_id
    required    string    query    **Definition**
    Key space ID
    **Constraints**
    The value must match the regular expression **^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$**.
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    string    query    **Definition**
    Pagination parameter, which specifies the number of records displayed on each page.
    **Constraints**
    The value must be a number.
    **Range**
    1-100
    **Default Value**
    **50**
  --marker
    optional    string    query    **Definition**
    Pagination parameter, which indicates the next page.
    **Constraints**
    The value must match the regular expression **^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$**.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud KMS ListKeyPolicy --cli-profile=profileName --project_id=value --keyspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  page_info.next_marker
    string    **Definition**
    Marker of the next page
    **Range**
    N/A
  page_info.current_count
    integer    **Definition**
    Number of records displayed on the current page
    **Range**
    N/A
  keyspace_policies.[N].policy_id
    string    **Definition**
    Key policy ID
    **Range**
    N/A
  keyspace_policies.[N].policy_name
    string    **Definition**
    Key policy name
    **Range**
    N/A
  keyspace_policies.[N].keyspace_id
    string    **Definition**
    Key space ID
    **Range**
    N/A
  keyspace_policies.[N].policy.version
    string    **Definition**
    Key policy version
    **Range**
    N/A
  keyspace_policies.[N].policy.validityPeriod.start_time
    string    **Definition**
    Effective time of a key policy
    **Range**
    N/A
  keyspace_policies.[N].policy.validityPeriod.end_time
    string    **Definition**
    Key policy expiration time
    **Range**
    N/A
  keyspace_policies.[N].policy.allowedAccessPoint.[N]
    array<string>    **Definition**
    Allowed access point ID list
    **Range**
    N/A
  keyspace_policies.[N].policy.allowed_data_security_zone.[N]
    array<string>    **Definition**
    Allowed data security zone ID list
    **Range**
    N/A
  keyspace_policies.[N].description
    string    **Definition**
    Key policy description
    **Range**
    N/A
  keyspace_policies.[N].created_by
    string    **Definition**
    Key policy creator
    **Range**
    N/A
  keyspace_policies.[N].create_time
    string    **Definition**
    Key policy creation time
    **Range**
    N/A
  keyspace_policies.[N].last_modify_time
    string    **Definition**
    Last modification time of the key policy
    **Range**
    N/A
  keyspace_policies.[N].last_access_time
    string    **Definition**
    Last access time of the key policy
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "keyspace_policies": [
    "string"
  ],
  "page_info": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
