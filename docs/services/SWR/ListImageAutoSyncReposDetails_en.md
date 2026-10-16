# ListImageAutoSyncReposDetails

Obtain all automatic image replication tasks of a repository.

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/sync_repo`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --namespace
    required    string    path    Organization name. Enter 1 to 64 characters, starting with a lowercase letter and ending with a lowercase letter or digit. Only lowercase letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. Periods, underscores, and hyphens cannot be placed next to each other. A maximum of two consecutive underscores are allowed.
  --repository
    required    string    path    Image repository name
```

## Examples

```bash
hcloud SWR ListImageAutoSyncReposDetails --cli-profile=profileName --namespace=value --repository=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].createdAt
    string    Creation time. It is the UTC standard time. Users need to calculate the offset based on the local time. For example, GMT+8 is 8 hours ahead the GMT time.
  [N].domainID
    string    Tenant ID
  [N].domainName
    string    Tenant name
  [N].id
    integer    ID
  [N].namespace
    string    Organization name
  [N].override
    boolean    Overwritten or not
  [N].remoteNamespace
    string    Target organization
  [N].remoteRegionId
    string    Target region
  [N].repoName
    string    Repository name
  [N].syncAuto
    boolean    Automatic replication
  [N].updatedAt
    string    Update time. It is the UTC standard time. Users need to calculate the offset based on the local time. For example, GMT+8 is 8 hours ahead the GMT time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "createdAt": "2020-04-17T02:11:03.53183Z",
    "domainID": "8b1e81************************633fb",
    "domainName": "p*********59",
    "id": 45,
    "namespace": "test",
    "override": true,
    "remoteNamespace": "sdsad",
    "remoteRegionId": "cn-north-1",
    "repoName": "grpc-helloworld",
    "syncAuto": true,
    "updatedAt": "2020-04-17T02:11:03.531831Z"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
