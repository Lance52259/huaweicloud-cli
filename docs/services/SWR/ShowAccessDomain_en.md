# ShowAccessDomain

Check the existence of a shared tenant.

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/manage/namespaces/{{namespace}}/repositories/{{repository}}/access-domains/{{access_domain}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --access_domain
    required    string    path    Shared account name
  --namespace
    required    string    path    Organization name. Enter 1 to 64 characters, starting with a lowercase letter and ending with a lowercase letter or digit. Only lowercase letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. Periods, underscores, and hyphens cannot be placed next to each other. A maximum of two consecutive underscores are allowed.
  --repository
    required    string    path    Image repository name
```

## Examples

```bash
hcloud SWR ShowAccessDomain --cli-profile=profileName --access_domain=value --namespace=value --repository=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  exist
    boolean    **true**: exist; **false**: not exist.
  namespace
    string    Organization name
  repository
    string    Image repository name
  access_domain
    string    Shared account name
  permit
    string    Permissions
  deadline
    string    Deadline
  description
    string    Description
  creator_id
    string    Creator ID
  creator_name
    string    Creator username
  created
    string    Time when an image is created. It is the UTC standard time.
  updated
    string    Time when an image is updated. It is the UTC standard time.
  status
    boolean    Status. **true**: valid; **false**: expired
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_domain": "xxx",
  "created": "2021-06-10T08:14:42.56632Z",
  "creator_id": "0504186e6a8010e01f3ec009a7279baa",
  "creator_name": "xxx",
  "deadline": "2021-10-01T16:00:00Z",
  "description": "description",
  "exist": true,
  "namespace": "group",
  "permit": "read",
  "repository": "busybox",
  "status": "\u0001true\n",
  "updated": "2021-06-10T08:14:42.566325Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
