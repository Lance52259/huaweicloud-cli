# CreateDryRunPolicy

This API is used to create a dry-run policy of a specified type. It can be called only from the organization's management account

- Service: Organizations (Organizations)
- API Version: v1
- Request: `POST /v1/organizations/dry-run-policies`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Language of the returned results.
  --content
    required    string    body    Policy text content to be added to the new policy.
  --description
    required    string    body    Optional description to be assigned to the policy.
  --name
    required    string    body    Name to be assigned to the policy.
  --type
    required    string    body    Type of the policy to be created. It can be service_control_policy.
  --tags.[N].key
    optional    string    body    Identifier or name of the tag key.
  --tags.[N].value
    optional    string    body    String value associated with the tag key. You can set the tag value to an empty string, but cannot set it to NULL.
```

## Examples

1. Run `hcloud Organizations CreateDryRunPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Organizations CreateDryRunPolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "content": "value",
    "description": "value",
    "name": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "type": "value"
  }
}
```

```bash
hcloud Organizations CreateDryRunPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "policy": {
    "content": "{\"Version\":\"5.0\",\"Statement\":[{\"Sid\":\"Statement1\",\"Effect\":\"Allow\",\"Action\":[\"*\"],\"Resource\":[\"*\"]}]}",
    "policy_summary": {
      "description": "auto0923160642938XHxSPolicydesc",
      "id": "p-b4wpejd02o66g0pvfinvsatp4t9krfum",
      "is_builtin": false,
      "name": "auto092316064293806EYPolicyName",
      "type": "service_control_policy",
      "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:policy:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/service_control_policy/p-b4wpejd02o66g0pvfinvsatp4t9krfum"
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
