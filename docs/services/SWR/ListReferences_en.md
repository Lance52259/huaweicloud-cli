# ListReferences

Query the list of signed image tags associated with a signing image

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/{{tag}}/references`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --namespace
    required    string    path    Organization name. Enter 1 to 64 characters, starting with a lowercase letter and ending with a lowercase letter or digit. Only lowercase letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. Periods, underscores, and hyphens cannot be placed next to each other. A maximum of two consecutive underscores are allowed.
  --repository
    required    string    path    Image repository name
  --tag
    required    string    path    Image tag name of cosign signature image
  --limit
    optional    integer    query    Number of returned records,default 10,max 10. Parameters **marker** and **limit** should always be used together.
  --marker
    optional    string    query    Specifies the start index for pagination query.
```

## Examples

1. Run `hcloud SWR ListReferences --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListReferences --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "namespace": "value",
    "repository": "value",
    "tag": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

```bash
hcloud SWR ListReferences --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  next_marker
    string    Start position for querying data on the next page during pagination query.
  has_more
    boolean    Indicates whether there is more data on the next page during pagination query.
  tags.[N]
    array<string>    Image tag list
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "has_more": true,
  "next_marker": "Mjk3ODcwOjA=",
  "tags": [
    "latest"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
