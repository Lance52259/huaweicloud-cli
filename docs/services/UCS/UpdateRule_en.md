# UpdateRule

Updating a permission policy

- Service: UCS (UCS)
- API Version: v1
- Request: `PUT /v1/permissions/rules/{{ruleid}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --ruleid
    required    string    path    Permission policy ID
  --spec.contents.[N].resources.[N]
    optional    array<string>    body    Resource list
  --spec.contents.[N].verbs.[N]
    optional    array<string>    body    Action list
  --spec.description
    optional    string    body    Permission policy description
  --spec.iamUserIDs.[N]
    optional    array<string>    body    IAM user information associated with the permission policy
  --spec.type
    optional    string    body    Permission policy type. The value can be **readonly**, **develop**, **admin**, or **custom**.
```

## Examples

1. Run `hcloud UCS UpdateRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS UpdateRule --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "spec": {
      "contents": [
        {
          "resources": [
            {}
          ],
          "verbs": [
            {}
          ]
        }
      ],
      "description": "value",
      "iamUserIDs": [
        {}
      ],
      "type": "value"
    }
  },
  "path": {
    "ruleid": "value"
  }
}
```

```bash
hcloud UCS UpdateRule --cli-profile=profileName --cli-jsonInput=request.json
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
