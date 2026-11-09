# ListRepositoryLabels

This API is used to obtain a repository tag list.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/labels`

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
  --include_expired
    optional    boolean    query    **Definition:**
    Whether it includes invalid tags.
    **Constraints:**
    N/A.
    **Value range:**
    - **true**: Yes.
    - **false**: No.
    **Default value:**
    true
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --search
    optional    string    query    **Definition:**
    Search keywords. The tag name can be fuzzily matched.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  --sort
    optional    string    query    **Definition**:
    Sorting order
    **Constraints**:
    N/A
    **Value range**:
    - name_asc: Sort by tag name in ascending order.
    - name_desc: Sort by tag name in descending order.
    - created_asc: Sort by tag creation time in ascending order.
    - created_desc: Sort by tag creation time in descending order.
    -*updated_asc: Sort by tag update time in ascending order.
    - updated_desc: Sort by tag update time in descending order.
    **Default value**:
    name_asc
  --view
    optional    string    query    **Definition:**
    Result set attribute. Different results are returned based on the given parameters.
    **Constraints:**
    N/A.
    **Value range:**
    - **simple**: Return brief information.
    - **basic**: Return basic information.
    - **detail**: Return detailed information.
    **Default value:**
    basic
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListRepositoryLabels/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListRepositoryLabels/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "include_expired": true,
    "limit": 1,
    "offset": 1,
    "search": "value",
    "sort": "value",
    "view": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListRepositoryLabels/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N]
    array<string>    Tag list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "color": "#6BC950",
    "description": "",
    "expires_at": "2025-06-10T00:00:00Z",
    "id": 115,
    "is_expired": true,
    "is_repository_label": true,
    "name": "bug",
    "open_merge_requests_count": 0,
    "priority": 0,
    "text_color": "#FFFFFF"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
