# ListNamespaces

Query the list of organizations.

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/manage/namespaces`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --filter
    optional    string    query    namespace::{namespace}|mode::{mode} should be filled in. {namespace} indicates the organization name. If {mode} is not set, the list of organizations on which you have permission is displayed. Set to visible to see a list of visible organizations .(For some organizations, the warehouse has the permission but the organization does not.)
  --namespace
    optional    string    query    Organization name. Enter 1 to 64 characters, starting with a lowercase letter and ending with a lowercase letter or digit. Only lowercase letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. Periods, underscores, and hyphens cannot be placed next to each other. A maximum of two consecutive underscores are allowed.
```

## Examples

```bash
hcloud SWR ListNamespaces --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  namespaces.[N].id
    integer    id
  namespaces.[N].name
    string    Organization name. Enter 1 to 64 characters, starting with a lowercase letter and ending with a lowercase letter or digit. Only lowercase letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. Periods, underscores, and hyphens cannot be placed next to each other. A maximum of two consecutive underscores are allowed.
  namespaces.[N].creator_name
    string    IAM user name
  namespaces.[N].auth
    integer    User role **7**: Manage. **3**: Write. **1**: Read.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "namespaces": [
    {
      "auth": "\u00017\n",
      "creator_name": "username",
      "id": 1422,
      "name": "group"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
