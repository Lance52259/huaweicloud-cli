# ListRepositoryContributors

This API is used to obtain the list of repository contributors.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/contributors`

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
  --author
    optional    string    query    **Definition:**
    Committer.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --order_by
    optional    string    query    **Definition:**
    Sorting order.
    **Value range:**
    - **name**: Name.
    - **email**: Email.
    - **commits**: Number of commits.
  --ref_name
    optional    string    query    **Definition:**
    Branch or tag name.
    **Constraints:**
    Do not start with hyphen (-), period (.) refs, heads, refs, or remotes. Do not end with . / .lock. Spaces and the following characters are not supported: [ \ < ~ ^ : ? * ! ( ) ' " |
    **Value range:**
    1 to 200 characters.
    **Default value:**
    Default branch of the repository.
  --skip_merge
    optional    boolean    query    **Definition:**
    Whether to skip the merge.
    **Constraints:**
    N/A.
    **Value range:**
    - **false**: Skip the merge.
    - **true**: Do not skip the merge.
  --sort
    optional    string    query    **Definition:**
    Return sorting.
    - **asc**: It is returned by submitted quantity in ascending order.
    - **desc**: It is returned by submitted quantity in descending order.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListRepositoryContributors/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListRepositoryContributors/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "author": "value",
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "ref_name": "value",
    "skip_merge": true,
    "sort": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListRepositoryContributors/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].name
    string    **Definition:**
    Username.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  [N].email
    string    **Definition:**
    Email address.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  [N].commits
    integer    **Definition:**
    Commits.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  [N].nick_name
    string    **Definition:**
    Alias.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  [N].tenant_name
    string    **Definition:**
    Tenant name.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  [N].user_name
    string    **Definition:**
    Username.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "commits": 4,
    "email": "aaaa@example.com",
    "name": "abc",
    "nick_name": null,
    "tenant_name": "adc",
    "user_name": "sda"
  }
]
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.004403",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
