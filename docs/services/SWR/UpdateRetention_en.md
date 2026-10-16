# UpdateRetention

Modify an image retention policy.

- Service: SWR (SWR)
- API Version: v2
- Request: `PATCH /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/retentions/{{retention_id}}`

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
  --algorithm
    required    string    body    Retention policy matching rule. The value is **or**.
  --rules.[N].params
    required    object    body    If **template** is set to **date_rule**, set **params*** to **{"days": "xxx"}**.
    If **template** is set to **tag_rule**, set **params** to **{"num": "xxx"}**.
  --rules.[N].tag_selectors.[N].kind
    required    string    body    Matching rule. The value can be **label** or **regexp**.
  --rules.[N].tag_selectors.[N].pattern
    required    string    body    If **kind** is set to **label**, set this parameter to the image tag. If **kind** is set to **regexp**, set this parameter to a regular expression.
  --rules.[N].template
    required    string    body    Retention policy type. The value can be **date_rule** and **tag_rule**.
```

## Examples

1. Run `hcloud SWR UpdateRetention --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR UpdateRetention --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "algorithm": "value",
    "rules": [
      {
        "params": "value",
        "tag_selectors": [
          {
            "kind": "value",
            "pattern": "value"
          }
        ],
        "template": "value"
      }
    ]
  },
  "path": {
    "namespace": "value",
    "repository": "value",
    "retention_id": 1
  }
}
```

```bash
hcloud SWR UpdateRetention --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
