# GetAuthorizations

This API is used to view the authorization information. 
This API applies to the following scenarios: When you need to know the current authorization status, review permission assignment, or manage permissions, you can use this API to view the authorization list. Before using this API, ensure that you have the permission to view authorization. After the query is complete, the authorization list is returned, including the authorized resources, authorization type, and authorization content. If you do not have the permission to view the authorization list or the authorization list does not exist, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/authorizations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts GetAuthorizations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts GetAuthorizations --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts GetAuthorizations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
