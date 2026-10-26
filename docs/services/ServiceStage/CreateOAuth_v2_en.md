# CreateOAuth

This API is used to create OAuth authorization for a Git repository.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `POST /v1/{{project_id}}/git/auths/{{repo_type}}/oauth`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --repo_type
    required    string    path    Repository type. Value: github, gitlab, or bitbucket.
  --tag
    optional    string    query    Site label. Example: ?tag=intl, which indicates an international site. This parameter is left blank by default.
  --code
    required    string    body    Query parameter in the redirection URL after Git repository authorization is performed.
  --name
    required    string    body    Authorization name.
  --state
    required    string    body    One-off authentication code and random string received after Git repository authorization is performed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ServiceStage CreateOAuth/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ServiceStage CreateOAuth/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "code": "value",
    "name": "value",
    "state": "value"
  },
  "path": {
    "project_id": "value",
    "repo_type": "value"
  },
  "query": {
    "tag": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ServiceStage CreateOAuth/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  authorization
    string    -
  authorization.avartar
    string    Repository Avatar.
  authorization.create_time
    integer    Creation time.
  authorization.name
    string    Authorization name.
  authorization.repo_home
    string    Repository homepage.
  authorization.repo_host
    string    Repository address.
  authorization.repo_type
    string    Repository type. Value: github, gitlab, bitbucket, or devcloud.
  authorization.repo_user
    string    Repository username.
  authorization.status
    integer    Status.
  authorization.token_type
    string    Repository authorization type.
  authorization.update_time
    integer    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "authorization": {
    "avartar": "https://avatars0.githubusercontent.com/u/23520076?v=4",
    "create_time": 1561968181671,
    "name": "github-pass",
    "repo_home": "https://github.com/demo",
    "repo_host": "https://api.github.com",
    "repo_type": "github",
    "repo_user": "demo",
    "status": 0,
    "token_type": "password",
    "update_time": 1561968181671
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
