# UpdateDryRunPolicy

This API is used to update the name, description, or content of a dry-run policy. If no parameters are provided, the policy remains unchanged. You cannot change the policy type. It can be called only from the organization's management account.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `PATCH /v1/organizations/dry-run-policies/{{policy_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Language of the returned results.
  --policy_id
    required    string    path    Unique ID of the policy.
  --content
    optional    string    body    Policy text content to be added to the new policy.
  --description
    optional    string    body    Optional description to be assigned to the policy.
  --name
    optional    string    body    Name to be assigned to the policy.
```

## Examples

1. Run `hcloud Organizations UpdateDryRunPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Organizations UpdateDryRunPolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "content": "value",
    "description": "value",
    "name": "value"
  },
  "path": {
    "policy_id": "value"
  }
}
```

```bash
hcloud Organizations UpdateDryRunPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policy": {
    "content": "{\"Version\":\"5.0\",\"Statement\":[{\"Sid\":\"Statement1\",\"Effect\":\"Allow\",\"Action\":[\"*\"],\"Resource\":[\"*\"]}]}",
    "policy_summary": {
      "description": "newdesc",
      "id": "p-xce633owqm0o1c929wno7l850z2rdr4m",
      "is_builtin": false,
      "name": "auto09231619598990t1HPolicyName",
      "type": "service_control_policy",
      "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:policy:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/service_control_policy/p-b4wpejd02o66g0pvfinvsatp4t9krfum"
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
