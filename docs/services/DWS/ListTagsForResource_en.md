# ListTagsForResource

Query the enterprise project information of a specified cluster.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/clusters/{{cluster_id}}/enterprise-projects`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    **Parameter Description**:
    Cluster ID. For details, see [Obtaining a Cluster ID](dws_02_00068.xml).
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --limit
    optional    integer    query    **Parameter Description**:
    Page size, default 10.
    **Constraints**:
    N/A.
    **Value Range**:
    Valid value greater than or equal to 1.
    **Default Value**:
    10
  --offset
    optional    integer    query    **Parameter Description**:
    Pagination offset, starting from 0, page number minus 1.
    **Constraints**:
    N/A.
    **Value Range**:
    Greater than or equal to 0
    **Default Value**:
    0
```

## Examples

```bash
hcloud DWS ListTagsForResource --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  sys_tags.[N].key
    string    **Parameter Description**:
    Tag key.
    **Constraints**:
    N/A.
    **Value Range**:
    - The maximum length of a tag key is 128 Unicode characters. An empty string is not allowed, and the first and last characters cannot be spaces;
    - Cannot contain \u201c=\u201d,\u201c*\u201d,\u201c<\u201d,\u201c>\u201d,\u201c\\\u201d,\u201c,\u201d,\u201c|\u201d,\u201c/\u201d;
    - Only uppercase letters (A-Z), lowercase letters (a-z), digits (0-9), special characters (hyphen -, underscore _), and Chinese characters are allowed;
    **Default Value**:
    N/A.
  sys_tags.[N].value
    string    **Parameter Description**:
    Tag value.
    **Constraints**:
    N/A.
    **Value Range**:
    - The maximum length of a tag value is 256 characters. The first and last characters cannot be spaces. An empty string is allowed.
    - Cannot contain \u201c=\u201d,\u201c*\u201d,\u201c<\u201d,\u201c>\u201d,\u201c\\\u201d,\u201c,\u201d,\u201c|\u201d,\u201c/\u201d.
    - Only uppercase letters (A-Z), lowercase letters (a-z), digits (0-9), special characters (hyphen -, underscore _), and Chinese characters are allowed.
    **Default Value**:
    N/A.
  count
    integer    **Parameter Description**:
    Tag count.
    **Value Range**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "sys_tags": [
    {
      "key": "key",
      "value": "value"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
