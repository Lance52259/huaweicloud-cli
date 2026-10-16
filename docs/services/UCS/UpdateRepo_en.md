# UpdateRepo

This API is used to update a repository source.

- Service: UCS (UCS)
- API Version: v1
- Request: `PUT /v1/configsets/repos/{{repoid}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --repoid
    required    string    path    Repository ID
  --gitRepositorySpec.interval
    optional    string    body    Interval for periodically checking repository updates. For example, **1m** indicates 1 minute.
  --gitRepositorySpec.ref.branch
    optional    string    body    Git branch to be checked out. If no other fields are defined, the **master** branch is checked out by default.
  --gitRepositorySpec.secretRef.name
    optional    string    body    Referent name
  --gitRepositorySpec.timeout
    optional    string    body    Timeout duration for Git operations (such as clone). The default value is 60 seconds.
  --gitRepositorySpec.url
    optional    string    body    Git repository address
  --name
    optional    string    body    Repository name
  --namespace
    optional    string    body    Namespace
  --repoType
    optional    string    body    Repository type. The value can be **Bucket**, **HelmChart**, **GitRepository**, or **HelmRepository**. Currently, only **GitRepository** is supported.
  --secretInfo.authMode
    optional    string    body    Authentication mode
  --secretInfo.secret
    optional    object    body    Secret that stores the authentication credential
```

## Examples

1. Run `hcloud UCS UpdateRepo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS UpdateRepo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "gitRepositorySpec": {
      "interval": "value",
      "ref": {
        "branch": "value"
      },
      "secretRef": {
        "name": "value"
      },
      "timeout": "value",
      "url": "value"
    },
    "name": "value",
    "namespace": "value",
    "repoType": "value",
    "secretInfo": {
      "authMode": "value",
      "secret": "value"
    }
  },
  "path": {
    "repoid": "value"
  }
}
```

```bash
hcloud UCS UpdateRepo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
