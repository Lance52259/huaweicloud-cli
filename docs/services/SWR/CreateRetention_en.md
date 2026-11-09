# CreateRetention

Add an image retention policy.

- Service: SWR (SWR)
- API Version: v2
- Request: `POST /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/retentions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --namespace
    required    string    path    Organization name. Enter 1 to 64 characters, starting with a lowercase letter and ending with a lowercase letter or digit. Only lowercase letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. Periods, underscores, and hyphens cannot be placed next to each other. A maximum of two consecutive underscores are allowed.
  --repository
    required    string    path    Image repository name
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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR CreateRetention --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR CreateRetention --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "algorithm": "string",
    "rules": [
      {
        "params": {},
        "tag_selectors": [
          {
            "kind": "string",
            "pattern": "string"
          }
        ],
        "template": "date_rule"
      }
    ]
  },
  "path": {
    "namespace": "value",
    "repository": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR CreateRetention --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  id
    integer    Image retention policy ID
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "id": "\u000134\n"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
