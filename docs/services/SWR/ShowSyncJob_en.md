# ShowSyncJob

Obtain information required for an image replication task.

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/sync_job`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --namespace
    required    string    path    Organization name. Enter 1 to 64 characters, starting with a lowercase letter and ending with a lowercase letter or digit. Only lowercase letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. Periods, underscores, and hyphens cannot be placed next to each other. A maximum of two consecutive underscores are allowed.
  --repository
    required    string    path    Image repository name
  --filter
    required    string    query    Enter **limit::{limit}|offset::{offset}|order::{order}**, where **{limit}** indicates the number of returned records, **{offset}** indicates the start index, and **{order}** indicates the sorting type, which can be set to **desc** (descending order) or **asc** (ascending order).
```

## Examples

```bash
hcloud SWR ShowSyncJob --cli-profile=profileName --namespace=value --repository=value --filter=value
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
  [N].status
    string    Synchronization status. The value can be **waiting**, **running**, **success**, **failed**, **timeout**, **cancel**, or **existed**.
  [N].syncOperatorId
    string    Operator ID
  [N].syncOperatorName
    string    Operator account name
  [N].tag
    string    Image tag
  [N].updatedAt
    string    updatedAt
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "createdAt": "2020-03-12T08:11:36.518144Z",
    "domainID": "0657**************************f60",
    "domainName": "h**********4",
    "id": 1,
    "namespace": "test",
    "override": false,
    "remoteNamespace": "remtens",
    "remoteRegionId": "cn-north-1",
    "repoName": "testrepo",
    "status": "success",
    "syncOperatorId": "065***********************10",
    "syncOperatorName": "h**********4",
    "tag": "8",
    "updatedAt": "2020-03-12T08:11:41.505499Z"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
