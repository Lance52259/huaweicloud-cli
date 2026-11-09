# ListRepositoryLanguages

This API is used to obtain statistics on the default branch language of the repository.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/languages`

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
```

## Examples

```bash
hcloud CodeArtsRepo ListRepositoryLanguages/v4 --cli-profile=profileName --repository_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  languages.[N].color
    string    **Definition**
    Color.
  languages.[N].label
    string    **Definition**
    Language type.
  languages.[N].value
    number    **Definition**
    Weight.
  status
    string    **Definition**
    Returned status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "languages": [
    {
      "color": "#3572A5",
      "label": "Python",
      "value": 100
    }
  ],
  "status": "success"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CH.00000001",
  "error_msg": "User authentication info not found."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.00401008",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CH.00402000",
  "error_msg": "The repository does not exist. Check and try again."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
