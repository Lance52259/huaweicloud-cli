# ShowRetention

Obtain the records of image retention policies.

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/retentions/{{retention_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --namespace
    required    string    path    Organization name. Enter 1 to 64 characters, starting with a lowercase letter and ending with a lowercase letter or digit. Only lowercase letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. Periods, underscores, and hyphens cannot be placed next to each other. A maximum of two consecutive underscores are allowed.
  --repository
    required    string    path    Image repository name
  --retention_id
    required    integer    path    Image retention policy ID
```

## Examples

```bash
hcloud SWR ShowRetention --cli-profile=profileName --namespace=value --repository=value --retention_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  algorithm
    string    Retention policy matching rule. The value is **or**.
  id
    integer    ID
  rules.[N].template
    string    Retention policy type. The value can be **date_rule** and **tag_rule**.
  rules.[N].params
    object    If **template** is set to **date_rule**, set **params*** to **{"days": "xxx"}**.
    If **template** is set to **tag_rule**, set **params** to **{"num": "xxx"}**.
  rules.[N].tag_selectors.[N].kind
    string    Matching rule. The value can be **label** or **regexp**.
  rules.[N].tag_selectors.[N].pattern
    string    If **kind** is set to **label**, set this parameter to the image tag. If **kind** is set to **regexp**, set this parameter to a regular expression.
  scope
    string    Reserved field
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "algorithm": "or",
  "id": 222,
  "rules": [
    {
      "params": {
        "days": "30"
      },
      "tag_selectors": [
        {
          "kind": "label",
          "pattern": "v5"
        },
        {
          "kind": "label",
          "pattern": "1.0.1"
        },
        {
          "kind": "regexp",
          "pattern": "^123$"
        }
      ],
      "template": "date_rule"
    }
  ],
  "scope": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
