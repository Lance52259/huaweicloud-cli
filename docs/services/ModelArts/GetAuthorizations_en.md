# GetAuthorizations

This API is used to view the authorization information. 
This API applies to the following scenarios: When you need to know the current authorization status, review permission assignment, or manage permissions, you can use this API to view the authorization list. Before using this API, ensure that you have the permission to view authorization. After the query is complete, the authorization list is returned, including the authorized resources, authorization type, and authorization content. If you do not have the permission to view the authorization list or the authorization list does not exist, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/authorizations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Definition**: Maximum number of records returned on each page
    **Constraints**: N/A
    **Range**: [1, 1000]
    **Default Value**: **1000**
  --offset
    optional    integer    query    **Definition**: Start page for pagination display
    **Constraints**: N/A
    **Range**: Non-negative integers
    **Default Value**: **0**
  --order
    optional    string    query    **Definition**: Sorting mode
    **Constraints**: N/A
    **Range**: Enums:
    - **ASC**: ascending order
    - **DESC**: descending order
    **Default Value**: **ASC**
  --sort_by
    optional    string    query    **Definition**: Sorting field
    **Constraints**: N/A
    **Range**: Enums:
    - **user_name**: IAM user
    - **create_time**: creation time
    **Default Value**: **user_name**
```

## Examples

1. Run `hcloud ModelArts GetAuthorizations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts GetAuthorizations --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "order": "value",
    "sort_by": "value"
  }
}
```

```bash
hcloud ModelArts GetAuthorizations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    number    Authorization information.
  auth.[N]
    array<string>    Authorization information list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "auth": [
    {
      "content": "modelarts_agency",
      "create_time": 15657747821288,
      "type": "agency",
      "user_id": "****d80fb058844ae8b82aa66d9fe****",
      "user_name": "iam-user01"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
