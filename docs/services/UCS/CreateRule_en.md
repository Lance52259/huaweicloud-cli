# CreateRule

This API is used to create a permission policy.

- Service: UCS (UCS)
- API Version: v1
- Request: `POST /v1/permissions/rules`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --metadata.name
    required    string    body    Permission policy name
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

1. Run `hcloud UCS CreateRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS CreateRule --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "metadata": {
      "name": "value"
    },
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
  }
}
```

```bash
hcloud UCS CreateRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  uid
    string    Permission policy UID
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "uid": "xxxx-xxxx-xxxx-xxxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
