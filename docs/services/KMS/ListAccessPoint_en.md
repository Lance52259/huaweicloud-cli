# ListAccessPoint

This API is used to query an access point.

- Service: KMS (KMS)
- API Version: v2
- Request: `GET /v1.0/{{project_id}}/kms/access-points`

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
hcloud KMS ListAccessPoint --cli-profile=profileName --project_id=value --keyspace_id=value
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
  access_points.[N].access_point_id
    string    **Definition**
    Access point ID
    **Range**
    N/A
  access_points.[N].keyspace_id
    string    **Definition**
    Key space ID
    **Range**
    N/A
  access_points.[N].access_point_name
    string    **Definition**
    Access point name
    **Range**
    N/A
  access_points.[N].state
    integer    **Definition**
    Access point status
    **Range**
    The value can be **0** (disabled) or **1** (enabled).
  access_points.[N].type
    integer    **Definition**
    Access point type
    **Range**
    The value can be **1** (ECS), **2** (CCE), or **3** (custom).
  access_points.[N].created_by
    string    **Definition**
    Access point creator
    **Range**
    N/A
  access_points.[N].create_time
    string    **Definition**
    Access point creation time
    **Range**
    N/A
  access_points.[N].lsat_modify_time
    string    **Definition**
    Last update time of the access point
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_points": [
    "string"
  ],
  "page_info": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
