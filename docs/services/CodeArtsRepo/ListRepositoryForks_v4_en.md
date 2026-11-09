# ListRepositoryForks

This API is used to obtain the fork list of a repository.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/forks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --repository_id
    required    integer    path    **Definition**
    You can call the API used to [[query all repositories of the user](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[query all repositories of the user](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the repository ID.
    **Constraints**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --order_by
    optional    string    query    **Definition:**
    Sorting field.
    **Constraints:**
    The value must be an enumerated value.
    **Value range:**
    - **created_at**: Creation time.
    - **updated_at**: Update time.
    **Default value:**
    created_at.
  --sort
    optional    string    query    **Definition:**
    Sorting order.
    **Constraints:**
    The value must be an enumerated value.
    **Value range:**
    - **asc**
    - **desc**
    **Default value:**
    desc.
  --view
    optional    string    query    **Definition:**
    View.
    **Constraints:**
    The value must be an enumerated value.
    **Value range:**
    - **basic**: Basic information.
    - **least**: Simplest information.
    **Default value:**
    least.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListRepositoryForks/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListRepositoryForks/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "sort": "value",
    "view": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListRepositoryForks/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N]
    array<object>    Repository information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "archived": false,
    "id": 2111851926,
    "name": "test",
    "path_with_namespace": "41bcec7bf2c84efea690e987ca98ee40/test",
    "product_id": "41bcec7bf2c84efea690e987ca98ee40",
    "product_name": "lhtest"
  },
  {
    "archived": false,
    "id": 2111965407,
    "name": "222",
    "path_with_namespace": "41bcec7bf2c84efea690e987ca98ee40/222",
    "product_id": "41bcec7bf2c84efea690e987ca98ee40",
    "product_name": "lhtest"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
